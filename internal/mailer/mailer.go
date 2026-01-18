package mailer

import (
	"context"
	"crypto/tls"
	"fmt"
	"time"

	"github.com/wneessen/go-mail"
)

type Config struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	From     string `mapstructure:"from"`
}

type Client struct {
	config Config
	client *mail.Client
}

type Message struct {
	To          []string
	Subject     string
	Body        string
	Attachments []string
	IsHTML      bool
}

func NewClient(config Config) (*Client, error) {
	client, err := mail.NewClient(
		config.Host,
		mail.WithPort(config.Port),
		mail.WithSMTPAuth(mail.SMTPAuthLogin),
		mail.WithUsername(config.Username),
		mail.WithPassword(config.Password),
		mail.WithTLSConfig(&tls.Config{ServerName: config.Host}),
	)
	if err != nil {
		client, err = mail.NewClient(
			config.Host,
			mail.WithPort(config.Port),
			mail.WithSMTPAuth(mail.SMTPAuthPlain),
			mail.WithUsername(config.Username),
			mail.WithPassword(config.Password),
			mail.WithTLSConfig(&tls.Config{ServerName: config.Host}),
		)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to create mailer client: %w", err)
	}

	return &Client{
		config: config,
		client: client,
	}, nil
}

func (c *Client) NewMessage(to []string, subject string, body string, attachments []string, isHTML bool) Message {
	return Message{
		To:          to,
		Subject:     subject,
		Body:        body,
		Attachments: attachments,
		IsHTML:      isHTML,
	}
}

func (c *Client) Send(ctx context.Context, msg Message) error {
	m := mail.NewMsg()
	if err := m.From(c.config.Username); err != nil {
		return fmt.Errorf("failed to set from address: %w", err)
	}
	if err := m.To(msg.To...); err != nil {
		return fmt.Errorf("failed to set to address: %w", err)
	}

	m.Subject(msg.Subject)

	for _, file := range msg.Attachments {
		m.AttachFile(file)
	}

	if msg.IsHTML {
		m.SetBodyString(mail.TypeTextHTML, msg.Body)
	} else {
		m.SetBodyString(mail.TypeTextPlain, msg.Body)
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	return c.client.DialAndSendWithContext(ctx, m)
}
