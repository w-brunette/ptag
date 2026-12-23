package handlers

import (
	"net/http"
	"testing"
)

func TestSessionCookie(t *testing.T) {
	for _, age := range []int{86400, -1} {
		d := Digital{Origin: "https://ptag.example"}
		cookie := d.sessionCookie("session", age)
		if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Domain != "" || cookie.MaxAge != age {
			t.Fatal("cookie incorreto")
		}
	}
}
