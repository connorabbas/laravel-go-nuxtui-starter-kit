package smtpmail_test

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"net/textproto"
	"strconv"
	"strings"
	"testing"
	"time"

	"app/support/smtpmail"

	"go.laravel.com/mail"
)

func TestSMTPDeliversMIMEAndKeepsBCCInTheEnvelope(t *testing.T) {
	transport := relay(t, func(_ net.Conn, session *textproto.Conn) {
		if !exchange(t, session, "EHLO ", "250 relay.test") ||
			!exchange(t, session, "MAIL FROM:<sender@example.test>", "250 sender accepted") ||
			!exchange(t, session, "RCPT TO:<to@example.test>", "250 recipient accepted") ||
			!exchange(t, session, "RCPT TO:<cc@example.test>", "250 recipient accepted") ||
			!exchange(t, session, "RCPT TO:<hidden@example.test>", "250 recipient accepted") ||
			!exchange(t, session, "DATA", "354 send message") {
			return
		}

		message, err := session.ReadDotBytes()
		if err != nil {
			t.Error(err)
			return
		}
		if strings.Contains(strings.ToLower(string(message)), "hidden@example.test") {
			t.Error("BCC recipient was exposed in the MIME message")
		}
		for _, field := range []string{"Subject: SMTP test", "multipart/alternative", "Plain body", "HTML body", "report.txt"} {
			if !strings.Contains(string(message), field) {
				t.Errorf("MIME message is missing %q", field)
			}
		}

		if exchange(t, session, "", "250 message accepted") {
			if line, err := session.ReadLine(); err != io.EOF {
				t.Errorf("expected the client to close after acceptance, got %q (%v)", line, err)
			}
		}
	})
	transport.Scheme = "smtp"

	if err := transport.Send(t.Context(), sampleEmail()); err != nil {
		t.Fatal(err)
	}
}

func TestSMTPClassifiesEnvelopeRejections(t *testing.T) {
	for _, test := range []struct {
		name      string
		reply     string
		code      int
		permanent bool
	}{
		{name: "temporarily unavailable", reply: "450 to@example.test is unavailable", code: 450},
		{name: "permanently rejected", reply: "550 no such mailbox: to@example.test", code: 550, permanent: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			transport := relay(t, func(_ net.Conn, session *textproto.Conn) {
				if exchange(t, session, "EHLO ", "250 relay.test") &&
					exchange(t, session, "MAIL FROM:", "250 sender accepted") &&
					exchange(t, session, "RCPT TO:", test.reply) {
					if line, err := session.ReadLine(); err == nil {
						t.Errorf("unexpected command after rejection: %q", line)
					}
				}
			})

			err := transport.Send(t.Context(), sampleEmail())
			want := fmt.Sprintf("smtp: set envelope recipient: relay returned %d", test.code)
			if err == nil || err.Error() != want {
				t.Fatalf("expected redacted error %q, got %v", want, err)
			}
			permanent, ok := err.(interface{ Permanent() bool })
			if got := ok && permanent.Permanent(); got != test.permanent {
				t.Errorf("permanent = %v, want %v", got, test.permanent)
			}
		})
	}
}

func TestSMTPRequiresSTARTTLSByDefault(t *testing.T) {
	transport := relay(t, func(_ net.Conn, session *textproto.Conn) {
		if exchange(t, session, "EHLO ", "250 relay.test") &&
			exchange(t, session, "STARTTLS", "454 TLS unavailable") {
			if line, err := session.ReadLine(); err == nil {
				t.Errorf("unexpected plaintext command after STARTTLS failed: %q", line)
			}
		}
	})
	transport.Scheme = "smtp"
	transport.Encryption = ""

	err := transport.Send(t.Context(), sampleEmail())
	if err == nil || err.Error() != "smtp: STARTTLS: relay returned 454" {
		t.Fatalf("expected STARTTLS failure, got %v", err)
	}
}

func TestSMTPAuthenticatesAfterSTARTTLS(t *testing.T) {
	fixture := httptest.NewTLSServer(nil)
	fixture.Close()
	roots := x509.NewCertPool()
	roots.AddCert(fixture.Certificate())

	transport := relay(t, func(conn net.Conn, session *textproto.Conn) {
		if !exchange(t, session, "EHLO ", "250-relay.test\r\n250 STARTTLS") ||
			!exchange(t, session, "STARTTLS", "220 ready for TLS") {
			return
		}

		session = textproto.NewConn(tls.Server(conn, fixture.TLS))
		auth := base64.StdEncoding.EncodeToString([]byte("\x00test-user\x00test-password"))
		if !exchange(t, session, "EHLO ", "250-relay.test\r\n250 AUTH PLAIN") ||
			!exchange(t, session, "AUTH PLAIN "+auth, "235 authenticated") ||
			!exchange(t, session, "MAIL FROM:", "250 sender accepted") ||
			!exchange(t, session, "RCPT TO:", "250 recipient accepted") ||
			!exchange(t, session, "DATA", "354 send message") {
			return
		}
		if _, err := session.ReadDotBytes(); err != nil {
			t.Error(err)
			return
		}
		exchange(t, session, "", "250 message accepted")
	})
	transport.Encryption = ""
	transport.Username = "test-user"
	transport.Password = "test-password"
	transport.RootCAs = roots

	email := sampleEmail()
	email.CC, email.BCC = nil, nil
	if err := transport.Send(t.Context(), email); err != nil {
		t.Fatal(err)
	}
}

func sampleEmail() *mail.Email {
	return &mail.Email{
		ID:          "smtp-test",
		From:        mail.Addr("sender@example.test"),
		To:          []mail.Address{mail.Addr("to@example.test")},
		CC:          []mail.Address{mail.Addr("cc@example.test")},
		BCC:         []mail.Address{mail.Addr("hidden@example.test")},
		Subject:     "SMTP test",
		Text:        "Plain body",
		HTML:        "<p>HTML body</p>",
		Attachments: []mail.Attachment{mail.AttachData([]byte("report"), "report.txt")},
	}
}

func relay(t *testing.T, serve func(net.Conn, *textproto.Conn)) smtpmail.Transport {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	t.Cleanup(func() {
		listener.Close()
		<-done
	})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Error(err)
			return
		}
		session := textproto.NewConn(conn)
		if exchange(t, session, "", "220 relay.test") {
			serve(conn, session)
		}
	}()

	port := listener.Addr().(*net.TCPAddr).Port
	return smtpmail.Transport{Host: "127.0.0.1", Port: strconv.Itoa(port), Encryption: "none"}
}

func exchange(t *testing.T, session *textproto.Conn, command, reply string) bool {
	t.Helper()
	if command != "" {
		line, err := session.ReadLine()
		if err != nil || !strings.HasPrefix(line, command) {
			t.Errorf("expected command %q, got %q (%v)", command, line, err)
			return false
		}
	}
	if err := session.PrintfLine("%s", reply); err != nil {
		t.Error(err)
		return false
	}
	return true
}
