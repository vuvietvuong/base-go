package mail

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strconv"
)

type ConfigEmail struct {
	SenderEmail    string
	SenderPassword string
	SmtpHost       string
	SmtpPort       int
}

func LoadConfigEmail() *ConfigEmail {
	port, _ := strconv.Atoi(os.Getenv("MAIL_PORT"))
	return &ConfigEmail{
		SenderEmail:    os.Getenv("SENDER_EMAIL"),
		SenderPassword: os.Getenv("SENDER_PASSWORD"),
		SmtpHost:       os.Getenv("MAIL_HOST"),
		SmtpPort:       port,
	}
}

type DataSendEmail struct {
	RecipientEmail string
	Subject        string
	Body           string
}

func SendEmail(data *DataSendEmail) {
	cf := LoadConfigEmail()
	// Authentication setup
	auth := smtp.PlainAuth("", cf.SenderEmail, cf.SenderPassword, cf.SmtpHost)

	tlsConfig := &tls.Config{
		ServerName: cf.SmtpHost,
	}

	// Connect to the SMTP server with TLS encryption
	client, err := smtp.Dial(fmt.Sprintf("%s:%d", cf.SmtpHost, cf.SmtpPort))
	if err != nil {
		log.Print("Error connecting to the SMTP server:", err)
		return
	}
	defer client.Close()

	if err = client.StartTLS(tlsConfig); err != nil {
		log.Print("Error starting TLS:", err)
		return
	}

	// Authenticate
	if err := client.Auth(auth); err != nil {
		log.Print("Error authenticating:", err)
		return
	}

	// Set sender and recipient
	if err := client.Mail(cf.SenderEmail); err != nil {
		log.Print("Error setting sender:", err)
		return
	}
	if err := client.Rcpt(data.RecipientEmail); err != nil {
		log.Print("Error setting recipient:", err)
		return
	}

	// Send email body
	wc, err := client.Data()
	if err != nil {
		log.Print("Error preparing email body:", err)
		return
	}
	defer wc.Close()

	msg := fmt.Sprintf("To: %s\r\nSubject: %s\r\n\r\n%s", data.RecipientEmail, data.Subject, data.Body)
	if _, err := fmt.Fprintf(wc, msg); err != nil {
		log.Print("Error sending email:", err)
		return
	}

	log.Print("Email sent successfully!")
}

func LoadFrontendHost() string {
	return os.Getenv("FE_HOST")
}
