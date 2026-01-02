# go-phone

A Go package for sending SMS messages via email-to-SMS gateways. Automatically tries all major US carriers until message delivery succeeds.

## Features

- Send SMS without knowing the recipient's carrier
- Supports 14+ major US carriers
- Email-to-SMS gateway integration (free)
- Simple, clean API
- No external dependencies beyond Go standard library

## Installation
```bash
go get github.com/pauldanielconway/go-phone
```

## Usage

### Basic Example
```go
package main

import (
    "log"
    "github.com/pauldanielconway/go-phone"
)

func main() {
    client, err := phone.NewClient(phone.Config{
        SMTPHost:     "smtp.gmail.com",
        SMTPPort:     "587",
        SMTPUsername: "your-email@gmail.com",
        SMTPPassword: "your-app-password",
        FromEmail:    "your-email@gmail.com",
    })
    if err != nil {
        log.Fatal(err)
    }

    err = client.SendSMS("555-123-4567", "Your verification code is: 123456")
    if err != nil {
        log.Fatal(err)
    }
}
```

### Send to Specific Carrier
```go
err = client.SendSMSToCarrier("555-123-4567", "Verizon", "Hello from Go!")
if err != nil {
    log.Fatal(err)
}
```

### Using with Gmail

1. Enable 2-factor authentication on your Google account
2. Generate an App Password at https://myaccount.google.com/apppasswords
3. Use the App Password (not your regular password) in the config
```go
client, err := phone.NewClient(phone.Config{
    SMTPHost:     "smtp.gmail.com",
    SMTPPort:     "587",
    SMTPUsername: "your-email@gmail.com",
    SMTPPassword: "your-16-char-app-password",
    FromEmail:    "your-email@gmail.com",
})
```

## Supported Carriers

- AT&T
- Verizon
- T-Mobile
- Sprint
- Boost Mobile
- Cricket
- U.S. Cellular
- Metro PCS
- Virgin Mobile
- Tracfone
- Ting
- Consumer Cellular
- C-Spire
- Page Plus

## How It Works

The package uses email-to-SMS gateways provided by carriers. When you send an SMS:

1. Your phone number is cleaned (removing dashes, spaces, etc.)
2. The message is truncated to 160 characters if needed
3. The package tries each carrier's email gateway sequentially
4. Returns success on the first successful delivery
5. Returns error only if all carriers fail

## Message Limitations

- Maximum 160 characters (SMS standard)
- No multimedia (MMS) support
- Delivery time depends on carrier (usually instant, can be delayed)
- Some carriers may block unknown senders

## Error Handling
```go
err := client.SendSMS("555-123-4567", "Test message")
if err != nil {
    // All carriers failed
    log.Printf("Failed to send SMS: %v", err)
}
```

## Testing
```bash
go test -v
```

## License

MIT

## Contributing

Pull requests welcome! Please ensure tests pass before submitting.