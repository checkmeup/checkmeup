package handler

// Integration tests for the notification-channel handlers (PRD notification-channels / ADR alerting),
// which replaced the old single telegram/email settings fields. Same
// conventions as the rest of this package: real Postgres (ADR testing), package
// handler so the unexported request/response types are reused directly, and
// withURLParam (maintenance_test.go) injects the chi "id" route param these
// handlers read.
//
// TestNotificationChannel's actual-send paths mirror the old
// TestTelegram/TestEmail boundary: telegram.Client with no bot token errors
// before any network call, so only the resulting 502 is testable; email.Sender
// with no Resend API key no-ops with a nil error (ADR alerting), so a real 204 is
// exercised for the email type.

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/checkmeup/checkmeup/internal/config"
	"github.com/checkmeup/checkmeup/internal/db"
	"github.com/checkmeup/checkmeup/internal/email"
	"github.com/checkmeup/checkmeup/internal/slack"
	"github.com/checkmeup/checkmeup/internal/telegram"
	"github.com/checkmeup/checkmeup/internal/twilio"
	"github.com/checkmeup/checkmeup/internal/webhook"
)

func testNotificationChannelHandler(t *testing.T) (*AuthHandler, *NotificationChannelHandler, *pgxpool.Pool) {
	t.Helper()
	pool := testPool(t)
	cfg := &config.Config{
		Env:           "development",
		JWTSecret:     testJWTSecret,
		JWTAccessTTL:  15 * time.Minute,
		JWTRefreshTTL: 7 * 24 * time.Hour,
		AppURL:        "http://localhost:5173",
	}
	authH := NewAuthHandler(cfg, pool)
	channelsH := NewNotificationChannelHandler(pool, telegram.NewClient(""), email.NewSender(""), webhook.NewClient(), slack.NewClient(), twilio.NewClient("", "", "", "", ""))
	return authH, channelsH, pool
}

func doChannelRequest(t *testing.T, method string, handler http.HandlerFunc, access *http.Cookie, id string, body any) *httptest.ResponseRecorder {
	t.Helper()
	return doMaintenanceRequest(t, method, handler, access, id, body)
}

// storedChannelURL reads a channel's url straight from the database — the
// API only ever returns it masked.
func storedChannelURL(t *testing.T, pool *pgxpool.Pool, id string) string {
	t.Helper()
	var u string
	if err := pool.QueryRow(context.Background(), "SELECT config->>'url' FROM notification_channels WHERE id = $1", id).Scan(&u); err != nil {
		t.Fatalf("read stored url: %v", err)
	}
	return u
}

func TestMaskChannelURL(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"https://hooks.slack.com/services/T0/B0/abcd1234", "https://hooks.slack.com/…1234"},
		{"https://example.com/hook?token=s3cr3t", "https://example.com/…cr3t"},
		{"abc", "…abc"},
	} {
		if got := maskChannelURL(tc.raw); got != tc.want {
			t.Errorf("maskChannelURL(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestListNotificationChannels(t *testing.T) {
	authH, channelsH, pool := testNotificationChannelHandler(t)

	t.Run("unauthenticated", func(t *testing.T) {
		w := doJSON(t, channelsH.ListNotificationChannels, http.MethodGet, "/api/v1/notification-channels", nil)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("want 401, got %d", w.Code)
		}
	})

	t.Run("empty for a fresh org", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		w := doAuthed(t, http.MethodGet, channelsH.ListNotificationChannels, u.access, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}
		channels := decodeBody[[]notificationChannelResponse](t, w)
		if len(channels) != 0 {
			t.Fatalf("want no channels for a fresh org, got %d", len(channels))
		}
	})

	t.Run("lists channels newest first", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		createChannel(t, channelsH, u.access, "telegram", map[string]any{"chatId": "111"}, "First")
		createChannel(t, channelsH, u.access, "email", map[string]any{"email": "a@b.com"}, "Second")

		w := doAuthed(t, http.MethodGet, channelsH.ListNotificationChannels, u.access, nil)
		channels := decodeBody[[]notificationChannelResponse](t, w)
		if len(channels) != 2 {
			t.Fatalf("want 2 channels, got %d", len(channels))
		}
		if channels[0].Name != "Second" {
			t.Fatalf("want newest first (Second), got %q", channels[0].Name)
		}
	})
}

// upgradeOrgPlan bumps a signed-up user's org to plan — SMS channel creation
// is blocked on the default Hobby plan (interim guard until ADR billing's credit
// quotas ship), so most sms tests need a paid plan to exercise past that gate.
func upgradeOrgPlan(t *testing.T, h *NotificationChannelHandler, u signedUpUser, plan db.Plan) {
	t.Helper()
	orgID := uuid.MustParse(u.resp.OrgID)
	if _, err := h.queries.UpdateOrgPlan(context.Background(), db.UpdateOrgPlanParams{
		ID: orgID, Plan: plan, BillingCycle: "monthly", SubscriptionStatus: "active",
	}); err != nil {
		t.Fatalf("seed plan: %v", err)
	}
}

func createChannel(t *testing.T, h *NotificationChannelHandler, access *http.Cookie, channelType string, config map[string]any, name string) notificationChannelResponse {
	t.Helper()
	w := doAuthed(t, http.MethodPost, h.CreateNotificationChannel, access, notificationChannelRequest{
		Type: channelType, Name: name, Config: config,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create channel: want 201, got %d: %s", w.Code, w.Body.String())
	}
	return decodeBody[notificationChannelResponse](t, w)
}

func TestCreateNotificationChannel(t *testing.T) {
	authH, channelsH, pool := testNotificationChannelHandler(t)

	t.Run("unauthenticated", func(t *testing.T) {
		w := doJSON(t, channelsH.CreateNotificationChannel, http.MethodPost, "/api/v1/notification-channels", notificationChannelRequest{
			Type: "telegram", Name: "X", Config: map[string]any{"chatId": "1"},
		})
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("want 401, got %d", w.Code)
		}
	})

	t.Run("missing name", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		w := doAuthed(t, http.MethodPost, channelsH.CreateNotificationChannel, u.access, notificationChannelRequest{
			Type: "telegram", Config: map[string]any{"chatId": "1"},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("unsupported type", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		w := doAuthed(t, http.MethodPost, channelsH.CreateNotificationChannel, u.access, notificationChannelRequest{
			Type: "discord", Name: "X", Config: map[string]any{"url": "https://example.com"},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400 for an unrecognised channel type, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("telegram missing chatId", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		w := doAuthed(t, http.MethodPost, channelsH.CreateNotificationChannel, u.access, notificationChannelRequest{
			Type: "telegram", Name: "X", Config: map[string]any{},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("email missing email", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		w := doAuthed(t, http.MethodPost, channelsH.CreateNotificationChannel, u.access, notificationChannelRequest{
			Type: "email", Name: "X", Config: map[string]any{},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("creates a telegram channel, enabled by default", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u.access, "telegram", map[string]any{"chatId": "98765"}, "Ops Telegram")
		if c.Type != "telegram" || c.Name != "Ops Telegram" || !c.Enabled {
			t.Fatalf("unexpected channel: %+v", c)
		}
		if c.Config["chatId"] != "98765" {
			t.Fatalf("want chatId 98765 round-tripped, got %v", c.Config["chatId"])
		}
	})

	t.Run("creates an email channel", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u.access, "email", map[string]any{"email": "ops@example.com"}, "Ops Email")
		if c.Type != "email" || c.Config["email"] != "ops@example.com" {
			t.Fatalf("unexpected channel: %+v", c)
		}
	})

	t.Run("webhook missing url", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		w := doAuthed(t, http.MethodPost, channelsH.CreateNotificationChannel, u.access, notificationChannelRequest{
			Type: "webhook", Name: "X", Config: map[string]any{},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("webhook url must be https", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		w := doAuthed(t, http.MethodPost, channelsH.CreateNotificationChannel, u.access, notificationChannelRequest{
			Type: "webhook", Name: "X", Config: map[string]any{"url": "http://example.com/hook"},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400 for a non-https URL, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("creates a webhook channel with a server-generated signing secret", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u.access, "webhook", map[string]any{"url": "https://example.com/hook"}, "Ops Webhook")
		if c.Type != "webhook" || c.Config["url"] != "https://example.com/…hook" {
			t.Fatalf("unexpected channel: %+v", c)
		}
		if got := storedChannelURL(t, pool, c.ID); got != "https://example.com/hook" {
			t.Fatalf("stored url = %q, want the unmasked one", got)
		}
		secret, _ := c.Config["secret"].(string)
		if secret == "" {
			t.Fatal("want a non-empty signing secret generated automatically (PRD webhook-alerts)")
		}
	})

	t.Run("a client-supplied secret is ignored — the server always generates its own", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u.access, "webhook", map[string]any{"url": "https://example.com/hook", "secret": "client-chosen"}, "Ops Webhook")
		if c.Config["secret"] == "client-chosen" {
			t.Fatal("want the server to ignore a client-supplied secret")
		}
	})

	t.Run("sms blocked on the Hobby plan (interim guard ahead of ADR billing credit quotas)", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		w := doAuthed(t, http.MethodPost, channelsH.CreateNotificationChannel, u.access, notificationChannelRequest{
			Type: "sms", Name: "X", Config: map[string]any{"phone_number": "+15005550006", "consent": "true"},
		})
		if w.Code != http.StatusPaymentRequired {
			t.Fatalf("want 402, got %d: %s", w.Code, w.Body.String())
		}
		body := decodeBody[map[string]string](t, w)
		if body["code"] != "plan_limit_reached" {
			t.Fatalf("want code plan_limit_reached, got %q", body["code"])
		}
	})

	t.Run("sms missing phone_number", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		w := doAuthed(t, http.MethodPost, channelsH.CreateNotificationChannel, u.access, notificationChannelRequest{
			Type: "sms", Name: "X", Config: map[string]any{"consent": "true"},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("sms phone_number must be E.164", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		w := doAuthed(t, http.MethodPost, channelsH.CreateNotificationChannel, u.access, notificationChannelRequest{
			Type: "sms", Name: "X", Config: map[string]any{"phone_number": "0501234567", "consent": "true"},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400 for a non-E.164 number, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("sms missing consent", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		w := doAuthed(t, http.MethodPost, channelsH.CreateNotificationChannel, u.access, notificationChannelRequest{
			Type: "sms", Name: "X", Config: map[string]any{"phone_number": "+15005550006"},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400 when consent isn't given, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("creates an sms channel with server-stamped consent_at, stripping the client's consent flag", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		c := createChannel(t, channelsH, u.access, "sms", map[string]any{"phone_number": "+15005550006", "consent": "true"}, "Ops SMS")
		if c.Config["phone_number"] != "+15005550006" {
			t.Fatalf("unexpected channel: %+v", c)
		}
		if _, ok := c.Config["consent"]; ok {
			t.Fatal("want the consent flag stripped from the persisted config")
		}
		consentAt, _ := c.Config["consent_at"].(string)
		if consentAt == "" {
			t.Fatal("want a server-stamped consent_at")
		}
	})

	t.Run("a client-supplied consent_at is ignored and overwritten with a server-stamped value", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		forged := "1970-01-01T00:00:00Z"
		c := createChannel(t, channelsH, u.access, "sms", map[string]any{
			"phone_number": "+15005550006", "consent": "true", "consent_at": forged,
		}, "Ops SMS")
		if c.Config["consent_at"] == forged {
			t.Fatal("want the client-supplied consent_at ignored, not persisted as-is")
		}
	})
	t.Run("creating a channel past the plan's limit gets 402 plan_limit_reached", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		for i := range 5 { // Hobby's notification channel limit (ADR billing)
			createChannel(t, channelsH, u.access, "telegram", map[string]any{"chatId": fmt.Sprintf("%d", i)}, fmt.Sprintf("chan-%d", i))
		}

		w := doAuthed(t, http.MethodPost, channelsH.CreateNotificationChannel, u.access, notificationChannelRequest{
			Type: "telegram", Name: "one too many", Config: map[string]any{"chatId": "6"},
		})
		if w.Code != http.StatusPaymentRequired {
			t.Fatalf("want 402, got %d: %s", w.Code, w.Body.String())
		}
		if body := decodeBody[map[string]string](t, w); body["code"] != "plan_limit_reached" {
			t.Fatalf("want code plan_limit_reached, got %q", body["code"])
		}
	})
}

func TestUpdateNotificationChannel(t *testing.T) {
	authH, channelsH, pool := testNotificationChannelHandler(t)

	t.Run("not found", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		w := doChannelRequest(t, http.MethodPatch, channelsH.UpdateNotificationChannel, u.access, "00000000-0000-0000-0000-000000000000", notificationChannelRequest{
			Name: "X", Config: map[string]any{"chatId": "1"},
		})
		if w.Code != http.StatusNotFound {
			t.Fatalf("want 404, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("another org's channel is not found (multi-tenancy)", func(t *testing.T) {
		u1 := signUpTestUser(t, authH, pool)
		u2 := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u1.access, "telegram", map[string]any{"chatId": "1"}, "X")

		w := doChannelRequest(t, http.MethodPatch, channelsH.UpdateNotificationChannel, u2.access, c.ID, notificationChannelRequest{
			Name: "Hijacked", Config: map[string]any{"chatId": "2"},
		})
		if w.Code != http.StatusNotFound {
			t.Fatalf("want 404, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("renames, updates config, and can disable", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u.access, "telegram", map[string]any{"chatId": "111"}, "Old name")

		enabled := false
		w := doChannelRequest(t, http.MethodPatch, channelsH.UpdateNotificationChannel, u.access, c.ID, notificationChannelRequest{
			Name: "New name", Config: map[string]any{"chatId": "222"}, Enabled: &enabled,
		})
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}
		updated := decodeBody[notificationChannelResponse](t, w)
		if updated.Name != "New name" || updated.Config["chatId"] != "222" || updated.Enabled {
			t.Fatalf("unexpected channel after update: %+v", updated)
		}
	})

	t.Run("config validated against the channel's existing type, which never changes", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u.access, "email", map[string]any{"email": "a@b.com"}, "X")

		w := doChannelRequest(t, http.MethodPatch, channelsH.UpdateNotificationChannel, u.access, c.ID, notificationChannelRequest{
			Name: "X", Config: map[string]any{}, // missing "email"
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("an empty or masked URL keeps the stored one (ADR alerting)", func(t *testing.T) {
		for _, tc := range []struct {
			name, channelType, stored, sent string
		}{
			{"empty webhook url", "webhook", "https://example.com/hook", ""},
			{"masked webhook url", "webhook", "https://example.com/hook", "https://example.com/…hook"},
			{"empty slack url", "slack", "https://hooks.slack.com/services/T0/B0/abcd1234", ""},
			{"masked slack url", "slack", "https://hooks.slack.com/services/T0/B0/abcd1234", "https://hooks.slack.com/…1234"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				u := signUpTestUser(t, authH, pool)
				c := createChannel(t, channelsH, u.access, tc.channelType, map[string]any{"url": tc.stored}, "X")

				w := doChannelRequest(t, http.MethodPatch, channelsH.UpdateNotificationChannel, u.access, c.ID, notificationChannelRequest{
					Name: "Renamed", Config: map[string]any{"url": tc.sent},
				})
				if w.Code != http.StatusOK {
					t.Fatalf("status = %d, want %d: %s", w.Code, http.StatusOK, w.Body.String())
				}
				if got := storedChannelURL(t, pool, c.ID); got != tc.stored {
					t.Fatalf("stored url = %q, want %q", got, tc.stored)
				}
			})
		}
	})

	t.Run("updating a webhook's URL keeps the original signing secret, ignoring any client-supplied value", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u.access, "webhook", map[string]any{"url": "https://example.com/hook"}, "Hook")
		originalSecret := c.Config["secret"]

		w := doChannelRequest(t, http.MethodPatch, channelsH.UpdateNotificationChannel, u.access, c.ID, notificationChannelRequest{
			Name: "Hook", Config: map[string]any{"url": "https://example.com/new-path", "secret": "attacker-supplied"},
		})
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}
		updated := decodeBody[notificationChannelResponse](t, w)
		if got := storedChannelURL(t, pool, c.ID); got != "https://example.com/new-path" {
			t.Fatalf("stored url = %q, want the URL updated", got)
		}
		if updated.Config["secret"] != originalSecret {
			t.Fatalf("want the secret preserved (%v), got %v", originalSecret, updated.Config["secret"])
		}
	})

	t.Run("updating an sms channel with the same number carries consent forward without re-requiring it", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		c := createChannel(t, channelsH, u.access, "sms", map[string]any{"phone_number": "+15005550006", "consent": "true"}, "SMS")
		originalConsentAt := c.Config["consent_at"]

		// Rename only — same number, no "consent" field sent at all.
		w := doChannelRequest(t, http.MethodPatch, channelsH.UpdateNotificationChannel, u.access, c.ID, notificationChannelRequest{
			Name: "SMS renamed", Config: map[string]any{"phone_number": "+15005550006"},
		})
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}
		updated := decodeBody[notificationChannelResponse](t, w)
		if updated.Config["consent_at"] != originalConsentAt {
			t.Fatalf("want consent_at carried forward (%v), got %v", originalConsentAt, updated.Config["consent_at"])
		}
	})

	t.Run("changing an sms channel's number requires fresh consent", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		c := createChannel(t, channelsH, u.access, "sms", map[string]any{"phone_number": "+15005550006", "consent": "true"}, "SMS")

		w := doChannelRequest(t, http.MethodPatch, channelsH.UpdateNotificationChannel, u.access, c.ID, notificationChannelRequest{
			Name: "SMS", Config: map[string]any{"phone_number": "+15005550001"},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400 when the number changes without fresh consent, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("changing an sms channel's number with fresh consent stamps a new consent_at", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		c := createChannel(t, channelsH, u.access, "sms", map[string]any{"phone_number": "+15005550006", "consent": "true"}, "SMS")
		originalConsentAt := c.Config["consent_at"]
		// consent_at has second granularity (RFC3339) — sleep past a second
		// boundary so a freshly-stamped value is provably distinguishable
		// from the original, not just coincidentally in the same second.
		time.Sleep(1100 * time.Millisecond)

		w := doChannelRequest(t, http.MethodPatch, channelsH.UpdateNotificationChannel, u.access, c.ID, notificationChannelRequest{
			Name: "SMS", Config: map[string]any{"phone_number": "+15005550001", "consent": "true"},
		})
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}
		updated := decodeBody[notificationChannelResponse](t, w)
		if updated.Config["phone_number"] != "+15005550001" {
			t.Fatalf("want the new number saved, got %v", updated.Config["phone_number"])
		}
		if updated.Config["consent_at"] == originalConsentAt {
			t.Fatal("want a freshly stamped consent_at for the new number, not the old one carried forward")
		}
	})

	t.Run("a client-supplied consent_at is ignored when changing an sms channel's number", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		c := createChannel(t, channelsH, u.access, "sms", map[string]any{"phone_number": "+15005550006", "consent": "true"}, "SMS")

		forged := "1970-01-01T00:00:00Z"
		w := doChannelRequest(t, http.MethodPatch, channelsH.UpdateNotificationChannel, u.access, c.ID, notificationChannelRequest{
			Name: "SMS", Config: map[string]any{"phone_number": "+15005550001", "consent": "true", "consent_at": forged},
		})
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}
		updated := decodeBody[notificationChannelResponse](t, w)
		if updated.Config["consent_at"] == forged {
			t.Fatal("want the client-supplied consent_at ignored, not persisted as-is")
		}
	})

	t.Run("re-enabling a disabled channel is blocked once enabled channels are already at the plan limit (ADR billing)", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		orgID := uuid.MustParse(u.resp.OrgID)

		var channels []notificationChannelResponse
		for i := range 5 { // Hobby's notification channel limit
			channels = append(channels, createChannel(t, channelsH, u.access, "telegram", map[string]any{"chatId": fmt.Sprintf("%d", i)}, fmt.Sprintf("chan-%d", i)))
		}

		disableW := doChannelRequest(t, http.MethodPatch, channelsH.UpdateNotificationChannel, u.access, channels[0].ID, notificationChannelRequest{
			Type: "telegram", Name: channels[0].Name, Config: map[string]any{"chatId": "0"}, Enabled: boolPtr(false),
		})
		if disableW.Code != http.StatusOK {
			t.Fatalf("disable setup: want 200, got %d: %s", disableW.Code, disableW.Body.String())
		}

		// Directly create a 6th, already-enabled channel — simulating an org
		// over its limit (e.g. from a prior higher plan), so enabled count
		// is back at 5 (the limit) even with one disabled.
		if _, err := channelsH.queries.CreateNotificationChannel(context.Background(), db.CreateNotificationChannelParams{
			OrgID: orgID, Type: db.NotificationChannelTypeTelegram, Name: "extra", Config: []byte(`{"chatId":"extra"}`),
		}); err != nil {
			t.Fatalf("create extra channel: %v", err)
		}

		reEnableW := doChannelRequest(t, http.MethodPatch, channelsH.UpdateNotificationChannel, u.access, channels[0].ID, notificationChannelRequest{
			Type: "telegram", Name: channels[0].Name, Config: map[string]any{"chatId": "0"}, Enabled: boolPtr(true),
		})
		if reEnableW.Code != http.StatusPaymentRequired {
			t.Fatalf("want 402, got %d: %s", reEnableW.Code, reEnableW.Body.String())
		}
		body := decodeBody[map[string]string](t, reEnableW)
		if body["code"] != "plan_limit_reached" {
			t.Fatalf("want code plan_limit_reached, got %q", body["code"])
		}

		still, err := channelsH.queries.GetNotificationChannel(context.Background(), db.GetNotificationChannelParams{ID: uuid.MustParse(channels[0].ID), OrgID: orgID})
		if err != nil {
			t.Fatalf("get channel: %v", err)
		}
		if still.Enabled {
			t.Fatal("want the channel to remain disabled after the blocked re-enable")
		}
	})
}

func boolPtr(b bool) *bool { return &b }

func TestRegenerateWebhookSecret(t *testing.T) {
	authH, channelsH, pool := testNotificationChannelHandler(t)

	t.Run("not found", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		w := doChannelRequest(t, http.MethodPost, channelsH.RegenerateWebhookSecret, u.access, "00000000-0000-0000-0000-000000000000", nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("want 404, got %d", w.Code)
		}
	})

	t.Run("rejects non-webhook channels", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u.access, "telegram", map[string]any{"chatId": "1"}, "X")

		w := doChannelRequest(t, http.MethodPost, channelsH.RegenerateWebhookSecret, u.access, c.ID, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("another org's channel is not found (multi-tenancy)", func(t *testing.T) {
		u1 := signUpTestUser(t, authH, pool)
		u2 := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u1.access, "webhook", map[string]any{"url": "https://example.com/hook"}, "X")

		w := doChannelRequest(t, http.MethodPost, channelsH.RegenerateWebhookSecret, u2.access, c.ID, nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("want 404, got %d", w.Code)
		}
	})

	t.Run("rotates the secret without touching the URL", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u.access, "webhook", map[string]any{"url": "https://example.com/hook"}, "X")
		originalSecret := c.Config["secret"]

		w := doChannelRequest(t, http.MethodPost, channelsH.RegenerateWebhookSecret, u.access, c.ID, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}
		updated := decodeBody[notificationChannelResponse](t, w)
		if got := storedChannelURL(t, pool, c.ID); got != "https://example.com/hook" {
			t.Fatalf("stored url = %q, want it unchanged", got)
		}
		if updated.Config["secret"] == originalSecret {
			t.Fatal("want a new secret after regenerating")
		}
	})
}

func TestDeleteNotificationChannel(t *testing.T) {
	authH, channelsH, pool := testNotificationChannelHandler(t)

	t.Run("deletes a channel", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u.access, "telegram", map[string]any{"chatId": "1"}, "X")

		w := doChannelRequest(t, http.MethodDelete, channelsH.DeleteNotificationChannel, u.access, c.ID, nil)
		if w.Code != http.StatusNoContent {
			t.Fatalf("want 204, got %d: %s", w.Code, w.Body.String())
		}

		listW := doAuthed(t, http.MethodGet, channelsH.ListNotificationChannels, u.access, nil)
		channels := decodeBody[[]notificationChannelResponse](t, listW)
		if len(channels) != 0 {
			t.Fatalf("want channel gone after delete, got %d remaining", len(channels))
		}
	})

	t.Run("another org's channel is left alone (multi-tenancy)", func(t *testing.T) {
		u1 := signUpTestUser(t, authH, pool)
		u2 := signUpTestUser(t, authH, pool)
		c := createChannel(t, channelsH, u1.access, "telegram", map[string]any{"chatId": "1"}, "X")

		doChannelRequest(t, http.MethodDelete, channelsH.DeleteNotificationChannel, u2.access, c.ID, nil)

		listW := doAuthed(t, http.MethodGet, channelsH.ListNotificationChannels, u1.access, nil)
		channels := decodeBody[[]notificationChannelResponse](t, listW)
		if len(channels) != 1 {
			t.Fatalf("want the original owner's channel untouched, got %d", len(channels))
		}
	})
}

// TestTestNotificationChannel exercises the draft-config test endpoint, which
// doesn't require auth/org context — it tests a (possibly unsaved) type+config
// directly, same as the old TestTelegram/TestEmail design.
func TestTestNotificationChannel(t *testing.T) {
	authH, channelsH, pool := testNotificationChannelHandler(t)

	t.Run("unsupported type", func(t *testing.T) {
		w := doJSON(t, channelsH.TestNotificationChannel, http.MethodPost, "/api/v1/notification-channels/test", testNotificationChannelRequest{
			Type: "discord", Config: map[string]any{},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400 for an unrecognised channel type, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("telegram missing chatId", func(t *testing.T) {
		w := doJSON(t, channelsH.TestNotificationChannel, http.MethodPost, "/api/v1/notification-channels/test", testNotificationChannelRequest{
			Type: "telegram", Config: map[string]any{},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("telegram with no bot token configured surfaces as a 502", func(t *testing.T) {
		w := doJSON(t, channelsH.TestNotificationChannel, http.MethodPost, "/api/v1/notification-channels/test", testNotificationChannelRequest{
			Type: "telegram", Config: map[string]any{"chatId": "123"},
		})
		if w.Code != http.StatusBadGateway {
			t.Fatalf("want 502, got %d: %s", w.Code, w.Body.String())
		}
		body := decodeBody[map[string]string](t, w)
		if body["code"] != "telegram_error" {
			t.Fatalf("want code telegram_error, got %q", body["code"])
		}
	})

	t.Run("email with no Resend API key configured no-ops successfully (ADR alerting dev behavior)", func(t *testing.T) {
		w := doJSON(t, channelsH.TestNotificationChannel, http.MethodPost, "/api/v1/notification-channels/test", testNotificationChannelRequest{
			Type: "email", Config: map[string]any{"email": "ops@example.com"},
		})
		if w.Code != http.StatusNoContent {
			t.Fatalf("want 204, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("webhook missing url", func(t *testing.T) {
		w := doJSON(t, channelsH.TestNotificationChannel, http.MethodPost, "/api/v1/notification-channels/test", testNotificationChannelRequest{
			Type: "webhook", Config: map[string]any{},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("webhook posts a signed sample payload to a reachable endpoint", func(t *testing.T) {
		// validateChannelConfig requires https:// (PRD webhook-alerts), so this needs a
		// TLS test server — and a webhook.Client built around that server's
		// own *http.Client (which trusts its self-signed cert), since the
		// shared channelsH's client uses the default transport.
		var gotSig string
		var gotEvent map[string]any
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotSig = r.Header.Get(webhook.SignatureHeader)
			_ = json.NewDecoder(r.Body).Decode(&gotEvent)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		tlsTrustingH := NewNotificationChannelHandler(pool, telegram.NewClient(""), email.NewSender(""), webhook.NewClientWithHTTPClient(srv.Client()), slack.NewClient(), twilio.NewClient("", "", "", "", ""))
		w := doJSON(t, tlsTrustingH.TestNotificationChannel, http.MethodPost, "/api/v1/notification-channels/test", testNotificationChannelRequest{
			Type: "webhook", Config: map[string]any{"url": srv.URL},
		})
		if w.Code != http.StatusNoContent {
			t.Fatalf("want 204, got %d: %s", w.Code, w.Body.String())
		}
		if gotSig == "" {
			t.Fatal("want a signature header on the test request")
		}
		if gotEvent["eventType"] != "test" {
			t.Fatalf("want eventType \"test\", got %v", gotEvent["eventType"])
		}
	})

	t.Run("webhook with an unreachable endpoint surfaces as a 502", func(t *testing.T) {
		w := doJSON(t, channelsH.TestNotificationChannel, http.MethodPost, "/api/v1/notification-channels/test", testNotificationChannelRequest{
			Type: "webhook", Config: map[string]any{"url": "https://127.0.0.1:0"},
		})
		if w.Code != http.StatusBadGateway {
			t.Fatalf("want 502, got %d: %s", w.Code, w.Body.String())
		}
		body := decodeBody[map[string]string](t, w)
		if body["code"] != "webhook_error" {
			t.Fatalf("want code webhook_error, got %q", body["code"])
		}
	})

	t.Run("slack test message reports whether Slack accepted it", func(t *testing.T) {
		cases := []struct {
			name       string
			slackCode  int
			wantStatus int
		}{
			{"accepted", http.StatusOK, http.StatusNoContent},
			{"rejected", http.StatusNotFound, http.StatusBadGateway},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var gotText string
				srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					var msg map[string]any
					_ = json.NewDecoder(r.Body).Decode(&msg)
					gotText, _ = msg["text"].(string)
					w.WriteHeader(tc.slackCode)
				}))
				defer srv.Close()

				// Only a hooks.slack.com URL passes validation, so route that
				// host to the test server, verifying its certificate by the
				// name it was issued for.
				tr := srv.Client().Transport.(*http.Transport).Clone()
				tr.TLSClientConfig.ServerName = "example.com"
				tr.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
					return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
				}
				slackH := NewNotificationChannelHandler(pool, telegram.NewClient(""), email.NewSender(""), webhook.NewClient(),
					slack.NewClientWithHTTPClient(&http.Client{Transport: tr, Timeout: 5 * time.Second}), twilio.NewClient("", "", "", "", ""))

				w := doJSON(t, slackH.TestNotificationChannel, http.MethodPost, "/api/v1/notification-channels/test", testNotificationChannelRequest{
					Type: "slack", Config: map[string]any{"url": "https://hooks.slack.com/services/T000/B000/XXXX"},
				})
				if w.Code != tc.wantStatus {
					t.Fatalf("want %d, got %d: %s", tc.wantStatus, w.Code, w.Body.String())
				}
				if gotText == "" {
					t.Fatal("want the test message posted to Slack")
				}
				if tc.wantStatus == http.StatusBadGateway {
					if body := decodeBody[map[string]string](t, w); body["code"] != "slack_error" {
						t.Fatalf("want code slack_error, got %q", body["code"])
					}
				}
			})
		}
	})

	t.Run("sms missing consent", func(t *testing.T) {
		w := doJSON(t, channelsH.TestNotificationChannel, http.MethodPost, "/api/v1/notification-channels/test", testNotificationChannelRequest{
			Type: "sms", Config: map[string]any{"phone_number": "+15005550006"},
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("sms test-send blocked on the Hobby plan (same guard as create)", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		w := doAuthed(t, http.MethodPost, channelsH.TestNotificationChannel, u.access, testNotificationChannelRequest{
			Type: "sms", Config: map[string]any{"phone_number": "+15005550006", "consent": "true"},
		})
		if w.Code != http.StatusPaymentRequired {
			t.Fatalf("want 402, got %d: %s", w.Code, w.Body.String())
		}
		body := decodeBody[map[string]string](t, w)
		if body["code"] != "plan_limit_reached" {
			t.Fatalf("want code plan_limit_reached, got %q", body["code"])
		}
	})

	t.Run("sms with no Twilio account configured surfaces as a 502", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		w := doAuthed(t, http.MethodPost, channelsH.TestNotificationChannel, u.access, testNotificationChannelRequest{
			Type: "sms", Config: map[string]any{"phone_number": "+15005550006", "consent": "true"},
		})
		if w.Code != http.StatusBadGateway {
			t.Fatalf("want 502, got %d: %s", w.Code, w.Body.String())
		}
		body := decodeBody[map[string]string](t, w)
		if body["code"] != "sms_error" {
			t.Fatalf("want code sms_error, got %q", body["code"])
		}
	})

	t.Run("sms test-send is rate limited to 10 per minute per org", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		req := testNotificationChannelRequest{
			Type: "sms", Config: map[string]any{"phone_number": "+15005550006", "consent": "true"},
		}
		for i := range 10 {
			w := doAuthed(t, http.MethodPost, channelsH.TestNotificationChannel, u.access, req)
			if w.Code != http.StatusBadGateway {
				t.Fatalf("request %d: want 502 (sms_error, not yet rate limited), got %d: %s", i+1, w.Code, w.Body.String())
			}
		}
		w := doAuthed(t, http.MethodPost, channelsH.TestNotificationChannel, u.access, req)
		if w.Code != http.StatusTooManyRequests {
			t.Fatalf("11th request within a minute: want 429, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("sms test-send is capped at 10 per hour per org", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		orgID := uuid.MustParse(u.resp.OrgID)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		// Seed the hourly counter directly to simulate 10 sends already used
		// this hour, without waiting on real per-minute windows to exhaust it.
		hourlyWindow := time.Now().UTC().Truncate(time.Hour)
		if err := channelsH.smsTestHourlyLimiter.Counter().IncrementBy(orgID.String(), hourlyWindow, 10); err != nil {
			t.Fatalf("seeding hourly counter: %v", err)
		}
		req := testNotificationChannelRequest{
			Type: "sms", Config: map[string]any{"phone_number": "+15005550006", "consent": "true"},
		}
		w := doAuthed(t, http.MethodPost, channelsH.TestNotificationChannel, u.access, req)
		if w.Code != http.StatusTooManyRequests {
			t.Fatalf("want 429 once the hourly cap is reached, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("sms test-send is capped at 20 per day per org", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		orgID := uuid.MustParse(u.resp.OrgID)
		upgradeOrgPlan(t, channelsH, u, db.PlanSolo)
		dailyWindow := time.Now().UTC().Truncate(24 * time.Hour)
		if err := channelsH.smsTestDailyLimiter.Counter().IncrementBy(orgID.String(), dailyWindow, 20); err != nil {
			t.Fatalf("seeding daily counter: %v", err)
		}
		req := testNotificationChannelRequest{
			Type: "sms", Config: map[string]any{"phone_number": "+15005550006", "consent": "true"},
		}
		w := doAuthed(t, http.MethodPost, channelsH.TestNotificationChannel, u.access, req)
		if w.Code != http.StatusTooManyRequests {
			t.Fatalf("want 429 once the daily cap is reached, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("sms test-send rate limit is scoped per org, not global", func(t *testing.T) {
		u1 := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u1, db.PlanSolo)
		u2 := signUpTestUser(t, authH, pool)
		upgradeOrgPlan(t, channelsH, u2, db.PlanSolo)
		req := testNotificationChannelRequest{
			Type: "sms", Config: map[string]any{"phone_number": "+15005550006", "consent": "true"},
		}
		for i := range 10 {
			w := doAuthed(t, http.MethodPost, channelsH.TestNotificationChannel, u1.access, req)
			if w.Code != http.StatusBadGateway {
				t.Fatalf("org 1 request %d: want 502, got %d: %s", i+1, w.Code, w.Body.String())
			}
		}
		// A different org's quota is untouched by org 1 exhausting its own.
		w := doAuthed(t, http.MethodPost, channelsH.TestNotificationChannel, u2.access, req)
		if w.Code != http.StatusBadGateway {
			t.Fatalf("org 2's first request: want 502, got %d: %s", w.Code, w.Body.String())
		}
	})
}
