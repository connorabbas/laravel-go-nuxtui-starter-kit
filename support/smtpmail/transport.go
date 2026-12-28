package smtpmail

import (
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/textproto"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/mail"
)

type Transport struct {
	Scheme     string
	Host       string
	Port       string
	Encryption string
	Username   string
	Password   string

	// RootCAs overrides the system roots for a relay with a private CA.
	RootCAs *x509.CertPool
}

// Validate checks the SMTP settings without connecting to the relay.
func (t Transport) Validate() error {
	_, _, _, err := t.settings()
	return err
}

func (t Transport) settings() (string, string, string, error) {
	mode := cmp.Or(strings.TrimSpace(t.Encryption), "starttls")
	switch strings.TrimSpace(t.Scheme) {
	case "", "smtp":
		switch mode {
		case "starttls", "tls", "none":
		default:
			return "", "", "", errors.New("smtp: MAIL_ENCRYPTION must be starttls, tls, or none")
		}
	case "smtps":
		mode = "tls"
	default:
		return "", "", "", errors.New("smtp: MAIL_SCHEME must be smtp or smtps")
	}
	host := strings.TrimSpace(t.Host)
	if host == "" {
		return "", "", "", errors.New("smtp: MAIL_HOST is required")
	}
	if (t.Username == "") != (t.Password == "") {
		return "", "", "", errors.New("smtp: MAIL_USERNAME and MAIL_PASSWORD must be set together")
	}
	if mode == "none" && t.Username != "" {
		return "", "", "", errors.New("smtp: SMTP authentication requires TLS")
	}

	port := strings.TrimSpace(t.Port)
	if port == "" {
		port = "587"
		if mode == "tls" {
			port = "465"
		}
	} else {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return "", "", "", errors.New("smtp: MAIL_PORT must be between 1 and 65535")
		}
		port = strconv.Itoa(number)
	}

	return host, port, mode, nil
}

func (t Transport) Send(ctx context.Context, email *mail.Email) error {
	host, port, mode, err := t.settings()
	if err != nil {
		return permanentError{err}
	}

	message, err := email.MIME(ctx)
	if err != nil {
		return fmt.Errorf("smtp: encode message: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	err = t.deliver(ctx, email, message, host, port, mode)
	if err != nil && ctx.Err() != nil {
		return fmt.Errorf("smtp: deliver message: %w", ctx.Err())
	}
	return err
}

func (t Transport) deliver(ctx context.Context, email *mail.Email, message []byte, host, port, mode string) error {
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		return fmt.Errorf("smtp: connect: %w", err)
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()

	tlsConfig := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12, RootCAs: t.RootCAs}
	var smtpConn net.Conn = conn
	if mode == "tls" {
		smtpConn = tls.Client(conn, tlsConfig)
	}
	client, err := smtp.NewClient(smtpConn, host)
	if err != nil {
		return smtpError("open session", err)
	}
	if mode == "starttls" {
		if err := client.StartTLS(tlsConfig); err != nil {
			return smtpError("STARTTLS", err)
		}
	}
	if t.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", t.Username, t.Password, host)); err != nil {
			return smtpError("authenticate", err)
		}
	}
	if err := client.Mail(email.From.Email); err != nil {
		return smtpError("set envelope sender", err)
	}
	for _, recipient := range slices.Concat(email.To, email.CC, email.BCC) {
		if err := client.Rcpt(recipient.Email); err != nil {
			return smtpError("set envelope recipient", err)
		}
	}

	data, err := client.Data()
	if err != nil {
		return smtpError("start message data", err)
	}
	if _, err := data.Write(message); err != nil {
		return fmt.Errorf("smtp: write message data: %w", err)
	}
	if err := data.Close(); err != nil {
		return smtpError("accept message", err)
	}

	return nil
}

func smtpError(step string, err error) error {
	var reply *textproto.Error
	if errors.As(err, &reply) {
		// A relay can quote an address or other message details in its reply.
		return replyError{step: step, code: reply.Code}
	}
	var protocolError textproto.ProtocolError
	if errors.As(err, &protocolError) {
		return fmt.Errorf("smtp: %s: malformed relay reply", step)
	}
	return fmt.Errorf("smtp: %s: %w", step, err)
}

type replyError struct {
	step string
	code int
}

func (e replyError) Error() string {
	return fmt.Sprintf("smtp: %s: relay returned %d", e.step, e.code)
}

func (e replyError) Permanent() bool { return e.code >= 500 && e.code < 600 }

type permanentError struct{ error }

func (e permanentError) Permanent() bool { return true }
func (e permanentError) Unwrap() error   { return e.error }
