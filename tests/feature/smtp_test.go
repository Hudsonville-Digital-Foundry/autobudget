package feature_test

import (
	"crypto/tls"
	"strings"
	"testing"

	"go.laravel.com/mail"

	"autobudget/mailers"
	"autobudget/tests"
)

func TestSMTPSendsOverSTARTTLSAndSignsIn(t *testing.T) {
	c := tests.New(t)
	server := newSMTPServer(t, func(s *smtpServer) { s.startTLS = true })

	transport := &mailers.SMTPTransport{
		Settings:  mailers.SMTPSettings{Host: "127.0.0.1", Port: server.port(), Username: "apikey", Password: "secret", Encryption: mailers.StartTLS},
		TLSConfig: &tls.Config{RootCAs: server.roots()},
	}
	email := &mail.Email{
		ID:      "0123456789abcdef",
		From:    mail.Address{Name: "Autobudget", Email: "hello@example.com"},
		To:      []mail.Address{{Email: "sam@example.com"}},
		Subject: "Payday",
		Text:    "Transfer $553.85 to Bills.\n",
	}
	if err := transport.Send(c.Context(), email); err != nil {
		t.Fatal(err)
	}

	got := server.snapshot()
	if !got.secured || len(got.logins) != 1 || got.logins[0] != "apikey" {
		t.Errorf("secured %v, logins %v; want a STARTTLS connection signed in as apikey", got.secured, got.logins)
	}
	if got.from != "hello@example.com" || strings.Join(got.rcpts, ",") != "sam@example.com" || !strings.Contains(got.data, "Subject: Payday") {
		t.Errorf("envelope from %q to %v:\n%s", got.from, got.rcpts, got.data)
	}
}
