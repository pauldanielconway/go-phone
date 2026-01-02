package phone

import (
	"fmt"
	"net/smtp"
	"strings"
)

type Client struct {
	smtpHost     string
	smtpPort     string
	smtpUsername string
	smtpPassword string
	fromEmail    string
}

type Config struct {
	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
	FromEmail    string
}

var carrierGateways = []struct {
	name    string
	gateway string
}{
	{"AT&T", "@txt.att.net"},
	{"Verizon", "@vtext.com"},
	{"T-Mobile", "@tmomail.net"},
	{"Sprint", "@messaging.sprintpcs.com"},
	{"Boost Mobile", "@sms.myboostmobile.com"},
	{"Cricket", "@sms.cricketwireless.net"},
	{"U.S. Cellular", "@email.uscc.net"},
	{"Metro PCS", "@mymetropcs.com"},
	{"Virgin Mobile", "@vmobl.com"},
	{"Tracfone", "@mmst5.tracfone.com"},
	{"Ting", "@message.ting.com"},
	{"Consumer Cellular", "@mailmymobile.net"},
	{"C-Spire", "@cspire1.com"},
	{"Page Plus", "@vtext.com"},
}

func NewClient(config Config) (*Client, error) {
	if config.SMTPHost == "" {
		return nil, fmt.Errorf("SMTP host is required")
	}
	if config.SMTPPort == "" {
		config.SMTPPort = "587"
	}
	if config.SMTPUsername == "" {
		return nil, fmt.Errorf("SMTP username is required")
	}
	if config.SMTPPassword == "" {
		return nil, fmt.Errorf("SMTP password is required")
	}
	if config.FromEmail == "" {
		return nil, fmt.Errorf("from email is required")
	}

	return &Client{
		smtpHost:     config.SMTPHost,
		smtpPort:     config.SMTPPort,
		smtpUsername: config.SMTPUsername,
		smtpPassword: config.SMTPPassword,
		fromEmail:    config.FromEmail,
	}, nil
}

func (c *Client) SendSMS(phoneNumber, message string) error {
	cleanPhone := cleanPhoneNumber(phoneNumber)

	if len(message) > 160 {
		message = message[:160]
	}

	var lastErr error

	for _, carrier := range carrierGateways {
		smsEmail := cleanPhone + carrier.gateway

		err := c.sendEmail(smsEmail, message)
		if err == nil {
			return nil
		}

		lastErr = fmt.Errorf("%s failed: %w", carrier.name, err)
	}

	return fmt.Errorf("failed to send SMS via all carriers. Last error: %w", lastErr)
}

func (c *Client) SendSMSToCarrier(phoneNumber, carrierName, message string) error {
	cleanPhone := cleanPhoneNumber(phoneNumber)

	if len(message) > 160 {
		message = message[:160]
	}

	var gateway string
	for _, cg := range carrierGateways {
		if strings.EqualFold(cg.name, carrierName) ||
			strings.Contains(strings.ToLower(cg.name), strings.ToLower(carrierName)) {
			gateway = cg.gateway
			break
		}
	}

	if gateway == "" {
		return fmt.Errorf("unknown carrier: %s", carrierName)
	}

	smsEmail := cleanPhone + gateway

	return c.sendEmail(smsEmail, message)
}

func (c *Client) sendEmail(toEmail, message string) error {
	emailBody := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: \r\n"+
			"\r\n"+
			"%s\r\n",
		c.fromEmail, toEmail, message)

	auth := smtp.PlainAuth("", c.smtpUsername, c.smtpPassword, c.smtpHost)
	addr := c.smtpHost + ":" + c.smtpPort

	return smtp.SendMail(
		addr,
		auth,
		c.fromEmail,
		[]string{toEmail},
		[]byte(emailBody),
	)
}

func cleanPhoneNumber(phone string) string {
	var result strings.Builder
	for _, char := range phone {
		if char >= '0' && char <= '9' {
			result.WriteRune(char)
		}
	}
	return result.String()
}
