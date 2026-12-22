package web

import (
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

const policy = "default-src 'self'; base-uri 'none'; object-src 'none'; frame-ancestors 'none'; form-action 'self'; img-src 'self' data: blob:"

// Security accepts forwarded information only from the configured TLS proxy.
func Security(origin string, proxy netip.Addr) echo.MiddlewareFunc {
	return security(origin, proxy, time.Now)
}

func security(origin string, proxy netip.Addr, now func() time.Time) echo.MiddlewareFunc {
	scheme, host, _ := strings.Cut(origin, "://")
	secure := scheme == "https"
	// Only local HTTP development accepts the other loopback name on the same port.
	localAlias := ""
	if name, port, err := net.SplitHostPort(host); !secure && err == nil {
		switch strings.ToLower(name) {
		case "127.0.0.1":
			localAlias = net.JoinHostPort("localhost", port)
		case "localhost":
			localAlias = net.JoinHostPort("127.0.0.1", port)
		}
	}
	var limits requestLimits
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			r := c.Request()
			h := c.Response().Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Content-Security-Policy", policy)
			h.Set("Referrer-Policy", "strict-origin")
			h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
			peer, err := netip.ParseAddrPort(r.RemoteAddr)
			if err != nil {
				return echo.ErrBadRequest
			}
			ip := peer.Addr().Unmap()
			if proxy.IsValid() && ip == proxy && r.TLS == nil {
				if !singleHeader(r, "X-Forwarded-Proto", "https") || len(r.Header.Values("X-Real-IP")) != 1 {
					return echo.ErrForbidden
				}
				ip, err = netip.ParseAddr(r.Header.Get("X-Real-IP"))
				if err != nil || ip.Zone() != "" {
					return echo.ErrBadRequest
				}
				ip = ip.Unmap()
			} else if secure && r.TLS == nil {
				return echo.ErrForbidden
			}
			if secure {
				if !strings.EqualFold(r.Host, host) {
					return echo.ErrForbidden
				}
				h.Set("Strict-Transport-Security", "max-age=31536000")
			}
			if r.Method == http.MethodPost {
				allowedHost := strings.EqualFold(r.Host, host) || (localAlias != "" && strings.EqualFold(r.Host, localAlias))
				if !allowedHost || !singleHeader(r, "Origin", scheme+"://"+r.Host) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
					return echo.ErrForbidden
				}
				r.Body = http.MaxBytesReader(c.Response(), r.Body, 6<<20)
			}
			if retry := limits.check(ip, r.Method, c.Path(), now()); retry > 0 {
				h.Set("Retry-After", strconv.Itoa(retry))
				h.Set("Cache-Control", "no-store")
				return echo.ErrTooManyRequests
			}
			return next(c)
		}
	}
}

func singleHeader(r *http.Request, name, value string) bool {
	values := r.Header.Values(name)
	return len(values) == 1 && strings.EqualFold(values[0], value)
}

type counts struct{ total, links, confirm, messages int }
type requestLimits struct {
	mu      sync.Mutex
	minute  int64
	clients map[netip.Addr]*counts
}

// The map is bounded and discarded at every minute boundary.
func (l *requestLimits) check(ip netip.Addr, method, path string, now time.Time) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	minute := now.Unix() / 60
	if l.clients == nil || minute > l.minute {
		l.minute = minute
		l.clients = make(map[netip.Addr]*counts)
	}
	retry := 60 - now.Second()
	n := l.clients[ip]
	if n == nil {
		if len(l.clients) >= 50000 {
			return retry
		}
		n = &counts{}
		l.clients[ip] = n
	}
	if n.total >= 180 {
		return retry
	}
	n.total++
	if method == http.MethodPost {
		switch path {
		case "/acesso", "/entrar":
			n.links++
			if n.links > 10 {
				return retry
			}
		case "/t/:id/mensagem":
			n.messages++
			if n.messages > 5 {
				return retry
			}
		case "/confirmar":
			n.confirm++
			if n.confirm > 30 {
				return retry
			}
		}
	}
	return 0
}
