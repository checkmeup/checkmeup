package worker

import (
	"context"

	"github.com/checkmeup/checkmeup/internal/db"
)

// remindOnboarding sends the one reminder a user gets when their account
// still has no monitor two days after sign-up (PRD onboarding). The query
// marks each user reminded as it picks them, so the reminder goes out once
// even with two processes running during a deploy; a send that fails is
// logged and not retried, since the reminder is a nudge, not an alert. The
// sends go out like alerts, apart from the tick, so Resend never delays a
// check.
func remindOnboarding(ctx context.Context, n Notifiers) {
	if n.Mailer == nil {
		return
	}
	users, err := n.Queries.ClaimOnboardingReminders(ctx)
	if err != nil {
		n.Logger.Error("worker: claim onboarding reminders", "err", err)
		return
	}
	for _, u := range users {
		GoAlert(ctx, func(ctx context.Context) { sendOnboardingReminder(n, u) })
	}
}

func sendOnboardingReminder(n Notifiers, u db.ClaimOnboardingRemindersRow) {
	if err := n.Mailer.SendOnboardingReminder(u.Email, n.AppURL); err != nil {
		n.Logger.Warn("worker: onboarding reminder failed", "user_id", u.ID, "err", err)
	}
}
