package email

import (
	"fmt"
	"log/slog"

	"github.com/resend/resend-go/v2"
)

// The two onboarding emails (PRD onboarding): a welcome right after sign-up,
// and one reminder two days later when the account still has no monitor.
// Replies go to the founder's mailbox, not to noreply: a new user's question
// is the feedback worth having.

// SendWelcome emails a new user the two steps that get an account going: a
// first monitor, then a status page for a client. appURL is the web app's
// origin (APP_URL).
func (s *Sender) SendWelcome(to, appURL string) error {
	body := fmt.Sprintf(`
<p>Welcome to Checkmeup.</p>
<p>Two steps get you set up:</p>
<ol>
<li><strong>Add your first monitor.</strong> A cron job, a site, an SSL certificate, a domain, a port or a DNS record: you hear about it before your client does. <a href="%[1]s/dashboard">Add a monitor</a></li>
<li><strong>Give your client a status page.</strong> A public page with their name and logo that shows their site is up. Send the link instead of answering "is the site down?" <a href="%[1]s/status-pages/new">Create a status page</a></li>
</ol>
<p>Questions or something missing? Reply to this email: it reaches me directly.</p>
<p>Andrew, who builds Checkmeup</p>
`, appURL)
	return s.sendOnboarding(to, "Welcome to Checkmeup", body)
}

// SendOnboardingReminder is the one reminder a user gets when their account
// still has no monitor two days after sign-up.
func (s *Sender) SendOnboardingReminder(to, appURL string) error {
	body := fmt.Sprintf(`
<p>You signed up for Checkmeup two days ago, but nothing is being watched yet.</p>
<p>The first monitor takes a minute: paste a site's address, a domain or a hostname, and Checkmeup emails you when it goes down or is about to expire. <a href="%[1]s/dashboard">Add your first monitor</a></p>
<p>If something stopped you, a missing feature, a confusing form or anything else, reply and tell me. This is the only reminder you'll get.</p>
<p>Andrew, who builds Checkmeup</p>
`, appURL)
	return s.sendOnboarding(to, "Your first Checkmeup monitor takes a minute", body)
}

func (s *Sender) sendOnboarding(to, subject, body string) error {
	if s.client == nil {
		slog.Warn("email sending skipped: RESEND_API_KEY not set", "to", to)
		return nil
	}
	_, err := s.client.Emails.Send(&resend.SendEmailRequest{
		From:    fromAddress,
		To:      []string{to},
		ReplyTo: founderAddress,
		Subject: subject,
		Html:    body,
	})
	return err
}
