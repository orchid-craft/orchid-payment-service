package emailService

import (
	"github.com/orchid-craft/orchid-payment-service/pkg/gomail"
)

type EmailServiceInterface interface {
	SendEmail(subject string, body string, to, cc, bcc []string) error
}

func GetEmailService() EmailServiceInterface {
	return gomail.NewService()
}
