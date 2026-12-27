package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

func message(path, from, to string) (*sesv2.SendEmailInput, error) {
	for _, address := range []string{from, to} {
		if _, err := mail.ParseAddress(address); err != nil {
			return nil, fmt.Errorf("confira SES_FROM e ADMIN_EMAIL")
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || !strings.HasSuffix(path, ".dump.age") || info.Size() > 28_000_000 {
		return nil, fmt.Errorf("anexo inválido ou acima de 28 MB")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(data, []byte("age-encryption.org/v1\n")) {
		return nil, fmt.Errorf("arquivo sem cabeçalho age")
	}
	name := filepath.Base(path)
	return &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(from),
		Destination:      &types.Destination{ToAddresses: []string{to}},
		Content: &types.EmailContent{Simple: &types.Message{
			Subject:     &types.Content{Data: aws.String("PTAG | Backup " + name)},
			Body:        &types.Body{Text: &types.Content{Data: aws.String("Salve o anexo e use scripts/restore.sh com a chave privada do backup.")}},
			Attachments: []types.Attachment{{FileName: &name, RawContent: data, ContentType: aws.String("application/octet-stream"), ContentTransferEncoding: "BASE64", ContentDisposition: "ATTACHMENT"}},
		}},
	}, nil
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("Uso: ptag-backup-mail arquivo.dump.age")
	}
	msg, err := message(os.Args[1], os.Getenv("SES_FROM"), os.Getenv("ADMIN_EMAIL"))
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if _, err = sesv2.NewFromConfig(cfg).SendEmail(ctx, msg); err != nil {
		log.Fatal(err)
	}
}
