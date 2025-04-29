package services

import (
	"crypto/tls"
	"fmt"

	"gopkg.in/mail.v2"
)

type EmailService struct {
	SMTPHost     string
	SMTPPort     int
	SMTPPassword string
	SenderEmail  string
	SenderName   string
}

func NewEmailService(sMTPHost string, sMTPPort int, sMTPPassword string, senderEmail string, senderName string) *EmailService {
	return &EmailService{
		SMTPHost:     sMTPHost,
		SMTPPort:     sMTPPort,
		SMTPPassword: sMTPPassword,
		SenderEmail:  senderEmail,
		SenderName:   senderName,
	}
}

func (s *EmailService) SendEmail(recipientEmail string, subject string, content string) error {
	message := mail.NewMessage()
	message.SetHeader("From", fmt.Sprintf("%s <%s>", s.SenderName, s.SenderEmail))
	message.SetHeader("To", recipientEmail)
	message.SetHeader("Subject", subject)
	message.SetBody("text/html", content)

	dialer := mail.NewDialer(s.SMTPHost, s.SMTPPort, s.SenderEmail, s.SMTPPassword)
	dialer.TLSConfig = &tls.Config{
		InsecureSkipVerify: true,
	}

	err := dialer.DialAndSend(message)
	if err != nil {
		return err
	}

	return nil
}
