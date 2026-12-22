package access

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"mime"
	"net"
	"net/smtp"
	"time"

	"github.com/w-brunette/ptag/src/internal/config"
)

func accessMessage(link string) string {
	return "Use o link abaixo para acessar ou criar sua conta na PTAG. Ele vale por 15 minutos e só pode ser usado uma vez.\r\n\r\n" + link + "\r\n\r\nNão compartilhe este link. Se não solicitou o acesso, ignore esta mensagem.\r\n"
}

type SendMail func(ctx context.Context, email, subject, body string) error

func (send SendMail) Links(origin string) Delivery {
	return func(ctx context.Context, email, code string) error {
		return send(ctx, email, "Seu link de acesso à PTAG", accessMessage(origin+"/confirmar?codigo="+code))
	}
}

func Mailer(cfg config.SMTP) SendMail {
	return func(_ context.Context, email, subject, body string) error {
		addr := cfg.Addr
		if addr == "" {
			log.Printf("PTAG local | %s: %s", subject, body)
			return nil
		}
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			return err
		}
		conn, err := net.DialTimeout("tcp", addr, 8*time.Second)
		if err != nil {
			return err
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(15 * time.Second))
		client, err := smtp.NewClient(conn, host)
		if err != nil {
			return err
		}
		defer client.Close()
		if err = client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
		if user := cfg.User; user != "" {
			if err = client.Auth(smtp.PlainAuth("", user, cfg.Password, host)); err != nil {
				return err
			}
		}
		from := cfg.From
		if err = client.Mail(from); err != nil {
			return err
		}
		if err = client.Rcpt(email); err != nil {
			return err
		}
		w, err := client.Data()
		if err != nil {
			return err
		}
		if _, err = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s", from, email, mime.QEncoding.Encode("utf-8", subject), body); err != nil {
			return err
		}
		return w.Close()
	}
}
