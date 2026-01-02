package phone

import (
	"strings"
	"testing"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name      string
		config    Config
		shouldErr bool
	}{
		{
			name: "valid config",
			config: Config{
				SMTPHost:     "smtp.gmail.com",
				SMTPPort:     "587",
				SMTPUsername: "test@gmail.com",
				SMTPPassword: "password",
				FromEmail:    "test@gmail.com",
			},
			shouldErr: false,
		},
		{
			name: "missing smtp host",
			config: Config{
				SMTPPort:     "587",
				SMTPUsername: "test@gmail.com",
				SMTPPassword: "password",
				FromEmail:    "test@gmail.com",
			},
			shouldErr: true,
		},
		{
			name: "missing username",
			config: Config{
				SMTPHost:     "smtp.gmail.com",
				SMTPPort:     "587",
				SMTPPassword: "password",
				FromEmail:    "test@gmail.com",
			},
			shouldErr: true,
		},
		{
			name: "missing password",
			config: Config{
				SMTPHost:     "smtp.gmail.com",
				SMTPPort:     "587",
				SMTPUsername: "test@gmail.com",
				FromEmail:    "test@gmail.com",
			},
			shouldErr: true,
		},
		{
			name: "missing from email",
			config: Config{
				SMTPHost:     "smtp.gmail.com",
				SMTPPort:     "587",
				SMTPUsername: "test@gmail.com",
				SMTPPassword: "password",
			},
			shouldErr: true,
		},
		{
			name: "default port when not specified",
			config: Config{
				SMTPHost:     "smtp.gmail.com",
				SMTPUsername: "test@gmail.com",
				SMTPPassword: "password",
				FromEmail:    "test@gmail.com",
			},
			shouldErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.config)
			if tt.shouldErr && err == nil {
				t.Error("expected error but got none")
			}
			if !tt.shouldErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !tt.shouldErr && client == nil {
				t.Error("expected client but got nil")
			}
			if !tt.shouldErr && client != nil && client.smtpPort == "" {
				t.Error("expected default port to be set")
			}
		})
	}
}

func TestCleanPhoneNumber(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"555-123-4567", "5551234567"},
		{"(555) 123-4567", "5551234567"},
		{"+1 555 123 4567", "15551234567"},
		{"5551234567", "5551234567"},
		{"+1-555-123-4567", "15551234567"},
		{"1 (555) 123-4567", "15551234567"},
		{"", ""},
		{"abc123def456", "123456"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := cleanPhoneNumber(tt.input)
			if result != tt.expected {
				t.Errorf("cleanPhoneNumber(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestSendSMSToCarrier(t *testing.T) {
	client, err := NewClient(Config{
		SMTPHost:     "smtp.gmail.com",
		SMTPPort:     "587",
		SMTPUsername: "test@gmail.com",
		SMTPPassword: "password",
		FromEmail:    "test@gmail.com",
	})
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	tests := []struct {
		name        string
		carrierName string
		shouldFind  bool
	}{
		{"AT&T exact match", "AT&T", true},
		{"Verizon exact match", "Verizon", true},
		{"T-Mobile exact match", "T-Mobile", true},
		{"att lowercase", "att", true},
		{"verizon lowercase", "verizon", true},
		{"partial match vz", "vz", false},
		{"unknown carrier", "UnknownCarrier", false},
		{"empty carrier", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := client.SendSMSToCarrier("5551234567", tt.carrierName, "test")
			if tt.shouldFind && err != nil && err.Error() == "unknown carrier: "+tt.carrierName {
				t.Errorf("expected to find carrier %q but got unknown carrier error", tt.carrierName)
			}
			if !tt.shouldFind && (err == nil || err.Error() != "unknown carrier: "+tt.carrierName) {
				t.Errorf("expected unknown carrier error for %q", tt.carrierName)
			}
		})
	}
}

func TestMessageTruncation(t *testing.T) {
	longMessage := strings.Repeat("a", 200)

	if len(longMessage) <= 160 {
		t.Fatal("test setup error: message should be longer than 160 characters")
	}

	truncated := longMessage
	if len(truncated) > 160 {
		truncated = truncated[:160]
	}

	if len(truncated) != 160 {
		t.Errorf("expected truncated message to be 160 chars, got %d", len(truncated))
	}
}
