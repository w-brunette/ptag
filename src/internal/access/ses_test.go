package access

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/smithy-go"
)

type fakeSES struct {
	request *sesv2.SendEmailInput
	err     error
}

func (f *fakeSES) SendEmail(ctx context.Context, in *sesv2.SendEmailInput, _ ...func(*sesv2.Options)) (*sesv2.SendEmailOutput, error) {
	f.request = in
	return nil, f.err
}

func TestSESDelivery(t *testing.T) {
	f := &fakeSES{}
	send := sesDelivery(f, "acesso@example.org").Links("https://ptag.example")
	if err := send(context.Background(), "cliente@example.org", "abc"); err != nil {
		t.Fatal(err)
	}
	msg := f.request
	if *msg.FromEmailAddress != "acesso@example.org" || len(msg.Destination.ToAddresses) != 1 || msg.Destination.ToAddresses[0] != "cliente@example.org" {
		t.Fatal("endereçamento incorreto")
	}
	body := *msg.Content.Simple.Body.Text.Data
	if !strings.Contains(body, "https://ptag.example/confirmar?codigo=abc") || !strings.Contains(body, "15 minutos") {
		t.Fatal("link ou prazo incorreto")
	}
	f.err = errors.New("falha no SES")
	if err := send(context.Background(), "cliente@example.org", "abc"); !errors.Is(err, f.err) {
		t.Fatal("erro do SES ignorado")
	}
}

func TestSESCredentials(t *testing.T) {
	for _, pair := range [][2]string{{"", ""}, {"id", "secret"}, {"", "secret"}, {"id", ""}} {
		err := validateCredentials(pair[0], pair[1])
		if (err != nil) != ((pair[0] == "") != (pair[1] == "")) {
			t.Fatal("validação de credenciais incompletas")
		}
	}
}
func TestSESErrorCode(t *testing.T) {
	err := &smithy.GenericAPIError{Code: "MessageRejected", Message: "private@example.org"}
	if got := sesErrorCode(err); got != "MessageRejected" {
		t.Fatalf("diagnóstico inesperado: %s", got)
	}
}
