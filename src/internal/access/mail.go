package access

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"net/smtp"
	"os"
	"time"
)

func accessMessage(link string) string {
	return "Confirme seu acesso à PTAG pelo link abaixo. Ele vale por 15 minutos e só pode ser usado uma vez.\r\n\r\n" + link + "\r\n\r\nNão compartilhe este link. Se não solicitou o acesso, ignore esta mensagem.\r\n"
}

func Mailer(origin string) Delivery {
	return func(_ context.Context, email, code string) error {
		link := origin + "/confirmar?codigo=" + code
		addr := os.Getenv("SMTP_ADDR")
		if addr == "" {
			log.Printf("PTAG local | link privado de uso único (15 min): %s", link)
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
		if user := os.Getenv("SMTP_USER"); user != "" {
			if err = client.Auth(smtp.PlainAuth("", user, os.Getenv("SMTP_PASSWORD"), host)); err != nil {
				return err
			}
		}
		from := os.Getenv("SMTP_FROM")
		if from == "" {
			return errors.New("defina SMTP_FROM")
		}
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
		if _, err = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: Acesso PTAG\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s", from, email, accessMessage(link)); err != nil {
			return err
		}
		return w.Close()
	}
}
