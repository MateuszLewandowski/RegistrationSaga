package email

import (
	"context"
	"crypto/tls"

	"github.com/mlewandowski/Registration/internal/config"
	gomail "gopkg.in/gomail.v2"
)

type EmailSender interface {
	SendEmail(ctx context.Context, to string, data map[string]any) error
}

type SmtpEmailSender struct {
	dialer *gomail.Dialer
}

func NewSmtpEmailSender(c config.Config) *SmtpEmailSender {
	d := gomail.NewDialer(
		c.SmtpHost,
		c.SmtpPort,
		c.SmtpUser,
		c.SmtpPass,
	)
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	return &SmtpEmailSender{
		dialer: d,
	}
}

func (s *SmtpEmailSender) SendEmail(ctx context.Context, to string, data map[string]any) error {
	return nil
}
