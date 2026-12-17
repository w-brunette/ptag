package access

import (
	"context"
	"errors"
	"log"
	"net/mail"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"github.com/aws/smithy-go"
)

type sender interface {
	SendEmail(context.Context, *sesv2.SendEmailInput, ...func(*sesv2.Options)) (*sesv2.SendEmailOutput, error)
}

func SES(ctx context.Context, origin, from string) (Delivery, error) {
	address, err := mail.ParseAddress(from)
	if err != nil || address.Address != from {
		return nil, errors.New("SES_FROM deve conter apenas o endereço do remetente")
	}
	if err := validateCredentials(os.Getenv("AWS_ACCESS_KEY_ID"), os.Getenv("AWS_SECRET_ACCESS_KEY")); err != nil {
		return nil, err
	}
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	if cfg.Region == "" {
		return nil, errors.New("defina AWS_REGION para o Amazon SES")
	}
	return sesDelivery(sesv2.NewFromConfig(cfg), origin, from), nil
}

func sesDelivery(client sender, origin, from string) Delivery {
	return func(ctx context.Context, email, token string) error {
		ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		text := func(s string) *types.Content {
			return &types.Content{Charset: aws.String("UTF-8"), Data: aws.String(s)}
		}
		_, err := client.SendEmail(ctx, &sesv2.SendEmailInput{
			FromEmailAddress: aws.String(from),
			Destination:      &types.Destination{ToAddresses: []string{email}},
			Content: &types.EmailContent{Simple: &types.Message{
				Subject: text("Seu link de acesso à PTAG"),
				Body:    &types.Body{Text: text(accessMessage(origin + "/confirmar?codigo=" + token))},
			}},
		})
		if err != nil {
			log.Printf("Amazon SES SendEmail falhou: %s", sesErrorCode(err))
		}
		return err
	}
}

// Both can be unset when the SDK uses an AWS profile or IAM role.
func validateCredentials(id, secret string) error {
	if id == "" && secret != "" {
		return errors.New("Amazon SES: falta AWS_ACCESS_KEY_ID")
	}
	if id != "" && secret == "" {
		return errors.New("Amazon SES: falta AWS_SECRET_ACCESS_KEY")
	}
	return nil
}

func sesErrorCode(err error) string {
	var api smithy.APIError
	switch {
	case errors.As(err, &api):
		return api.ErrorCode()
	case errors.Is(err, context.DeadlineExceeded):
		return "tempo de envio esgotado"
	case errors.Is(err, context.Canceled):
		return "requisição cancelada"
	default:
		return "falha no SDK, nas credenciais ou na conexão com a AWS"
	}
}
