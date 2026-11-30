package worker

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/checkmeup/checkmeup/internal/db"
	"github.com/checkmeup/checkmeup/internal/email"
)

// signedUpAgo moves a user's sign-up back by interval (a Postgres interval).
func signedUpAgo(t *testing.T, pool *pgxpool.Pool, id uuid.UUID, interval string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(),
		"UPDATE users SET created_at = NOW() - $2::interval WHERE id = $1", id, interval); err != nil {
		t.Fatalf("backdate user: %v", err)
	}
}

func reminderSent(t *testing.T, pool *pgxpool.Pool, id uuid.UUID) bool {
	t.Helper()
	var sent bool
	if err := pool.QueryRow(context.Background(),
		"SELECT onboarding_reminder_sent_at IS NOT NULL FROM users WHERE id = $1", id).Scan(&sent); err != nil {
		t.Fatalf("read reminder: %v", err)
	}
	return sent
}

// PRD onboarding: one reminder, two days after sign-up, only without a monitor.
func TestRemindOnboarding(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	n := Notifiers{Queries: queries, Mailer: email.NewSender(""), Logger: testLogger()}

	newUser := func(signedUp string, withMonitor bool) db.User {
		org := testOrg(t, queries, pool)
		u := testUser(t, queries, org.ID)
		if withMonitor {
			testSSLMonitor(t, queries, org.ID, "example.com")
		}
		signedUpAgo(t, pool, u.ID, signedUp)
		return u
	}

	due := newUser("49 hours", false)
	tooNew := newUser("47 hours", false)
	tooOld := newUser("8 days", false)
	hasMonitor := newUser("3 days", true)

	remindOnboarding(context.Background(), n)
	WaitForAlerts()

	if !reminderSent(t, pool, due.ID) {
		t.Error("a user 49 hours in without a monitor should be reminded")
	}
	for name, u := range map[string]db.User{"47 hours in": tooNew, "8 days in": tooOld, "with a monitor": hasMonitor} {
		if reminderSent(t, pool, u.ID) {
			t.Errorf("a user %s should not be reminded", name)
		}
	}

	again, err := queries.ClaimOnboardingReminders(context.Background())
	if err != nil {
		t.Fatalf("claim again: %v", err)
	}
	for _, r := range again {
		if r.ID == due.ID {
			t.Error("a user already reminded was claimed a second time")
		}
	}
}
