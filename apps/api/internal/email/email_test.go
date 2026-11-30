package email

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/resend/resend-go/v2"
)

// newTestSender builds a Sender whose resend client talks to a local
// httptest.Server instead of the real Resend API.
func newTestSender(t *testing.T, handler http.HandlerFunc) (*Sender, *[]resend.SendEmailRequest) {
	t.Helper()

	var requests []resend.SendEmailRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req resend.SendEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		requests = append(requests, req)
		handler(w, r)
	}))
	t.Cleanup(srv.Close)

	base, err := url.Parse(srv.URL + "/")
	if err != nil {
		t.Fatalf("parse test server url: %v", err)
	}

	s := NewSender("test-key")
	s.client.BaseURL = base
	return s, &requests
}

func okHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resend.SendEmailResponse{Id: "test-id"})
}

// ─── dev mode (no RESEND_API_KEY): every Send* is a silent no-op ───────────

func TestSender_DevModeSkipsSending(t *testing.T) {
	s := NewSender("")
	if s.client != nil {
		t.Fatalf("want nil client when apiKey is empty")
	}

	if err := s.SendPasswordReset("user@example.com", "https://checkmeup.net/reset"); err != nil {
		t.Fatalf("SendPasswordReset: want nil error in dev mode, got %v", err)
	}
	if err := s.SendAlertEmail("user@example.com", "subject", "<p>html</p>"); err != nil {
		t.Fatalf("SendAlertEmail: want nil error in dev mode, got %v", err)
	}
	if err := s.SendTestAlertEmail("user@example.com"); err != nil {
		t.Fatalf("SendTestAlertEmail: want nil error in dev mode, got %v", err)
	}
}

// ─── SendPasswordReset (local httptest.Server, no live network) ────────────

func TestSendPasswordReset(t *testing.T) {
	s, requests := newTestSender(t, okHandler)

	if err := s.SendPasswordReset("user@example.com", "https://checkmeup.net/reset/abc123"); err != nil {
		t.Fatalf("SendPasswordReset: %v", err)
	}

	if len(*requests) != 1 {
		t.Fatalf("want 1 request, got %d", len(*requests))
	}
	req := (*requests)[0]
	if req.From != fromAddress {
		t.Fatalf("want From %q, got %q", fromAddress, req.From)
	}
	if len(req.To) != 1 || req.To[0] != "user@example.com" {
		t.Fatalf("want To [user@example.com], got %v", req.To)
	}
	if req.Subject != "Reset your Checkmeup password" {
		t.Fatalf("unexpected subject: %q", req.Subject)
	}
	if !strings.Contains(req.Html, "https://checkmeup.net/reset/abc123") {
		t.Fatalf("want html to contain the reset URL, got %q", req.Html)
	}
}

// ─── SendAlertEmail / SendTestAlertEmail ────────────────────────────────────

func TestSendAlertEmail(t *testing.T) {
	s, requests := newTestSender(t, okHandler)

	if err := s.SendAlertEmail("alerts@example.com", "DOWN: my-monitor", "<p>it's down</p>"); err != nil {
		t.Fatalf("SendAlertEmail: %v", err)
	}

	req := (*requests)[0]
	if req.To[0] != "alerts@example.com" || req.Subject != "DOWN: my-monitor" || req.Html != "<p>it's down</p>" {
		t.Fatalf("unexpected request: %+v", req)
	}
}

func TestSendTestAlertEmail(t *testing.T) {
	s, requests := newTestSender(t, okHandler)

	if err := s.SendTestAlertEmail("alerts@example.com"); err != nil {
		t.Fatalf("SendTestAlertEmail: %v", err)
	}

	req := (*requests)[0]
	if req.Subject != "Checkmeup: test alert" {
		t.Fatalf("unexpected subject: %q", req.Subject)
	}
	if !strings.Contains(req.Html, "connected") {
		t.Fatalf("want canned 'connected' copy, got %q", req.Html)
	}
}

// ─── error propagation from the Resend API ──────────────────────────────────

func TestSend_PropagatesAPIError(t *testing.T) {
	s, _ := newTestSender(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"message":"resend is down"}`))
	})

	err := s.SendAlertEmail("alerts@example.com", "subject", "<p>html</p>")
	if err == nil {
		t.Fatal("want an error when the API returns a non-2xx response")
	}
	if !strings.Contains(err.Error(), "resend is down") {
		t.Fatalf("want error to surface the API message, got %v", err)
	}
}

// ─── onboarding emails (PRD onboarding) ────────────────────────────────────

func TestSender_OnboardingEmails(t *testing.T) {
	s, requests := newTestSender(t, okHandler)

	if err := s.SendWelcome("new@example.com", "https://checkmeup.net"); err != nil {
		t.Fatalf("SendWelcome: %v", err)
	}
	if err := s.SendOnboardingReminder("new@example.com", "https://checkmeup.net"); err != nil {
		t.Fatalf("SendOnboardingReminder: %v", err)
	}
	if len(*requests) != 2 {
		t.Fatalf("want 2 emails sent, got %d", len(*requests))
	}

	welcome, reminder := (*requests)[0], (*requests)[1]
	for _, req := range []resend.SendEmailRequest{welcome, reminder} {
		if len(req.To) != 1 || req.To[0] != "new@example.com" {
			t.Errorf("%q: want To new@example.com, got %v", req.Subject, req.To)
		}
		if req.From != fromAddress || req.ReplyTo != founderAddress {
			t.Errorf("%q: want From %q and ReplyTo %q, got %q and %q", req.Subject, fromAddress, founderAddress, req.From, req.ReplyTo)
		}
		if !strings.Contains(req.Html, `href="https://checkmeup.net/dashboard"`) {
			t.Errorf("%q: want a link to the dashboard", req.Subject)
		}
	}
	if welcome.Subject != "Welcome to Checkmeup" {
		t.Errorf("welcome subject: got %q", welcome.Subject)
	}
	if !strings.Contains(welcome.Html, `href="https://checkmeup.net/status-pages/new"`) {
		t.Error("the welcome email should link to a new status page")
	}
	if !strings.Contains(reminder.Html, "only reminder") {
		t.Error("the reminder should say it is the only one")
	}
}

func TestSender_OnboardingEmailsDevMode(t *testing.T) {
	s := NewSender("")
	if err := s.SendWelcome("new@example.com", "http://localhost:5173"); err != nil {
		t.Fatalf("SendWelcome: want nil error in dev mode, got %v", err)
	}
	if err := s.SendOnboardingReminder("new@example.com", "http://localhost:5173"); err != nil {
		t.Fatalf("SendOnboardingReminder: want nil error in dev mode, got %v", err)
	}
}
