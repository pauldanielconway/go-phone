// phone.go
package phone

import (
	"fmt"
	"net/smtp"
	"strings"
	"sync"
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

	type result struct {
		carrier string
		err     error
	}

	results := make(chan result, len(carrierGateways))
	var wg sync.WaitGroup

	for _, carrier := range carrierGateways {
		wg.Add(1)
		go func(cg struct{ name, gateway string }) {
			defer wg.Done()

			smsEmail := cleanPhone + cg.gateway
			err := c.sendEmail(smsEmail, message)
			results <- result{carrier: cg.name, err: err}
		}(carrier)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var successCarriers []string
	var failedCarriers []string

	for res := range results {
		if res.err == nil {
			successCarriers = append(successCarriers, res.carrier)
		} else {
			failedCarriers = append(failedCarriers, fmt.Sprintf("%s: %v", res.carrier, res.err))
		}
	}

	if len(successCarriers) == 0 {
		return fmt.Errorf("all carriers failed: %s", strings.Join(failedCarriers, "; "))
	}

	fmt.Printf("Successfully sent to carriers: %s\n", strings.Join(successCarriers, ", "))
	if len(failedCarriers) > 0 {
		fmt.Printf("Failed carriers: %s\n", strings.Join(failedCarriers, "; "))
	}

	return nil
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
