package email

import (
	"fmt"
	"log/slog"

	"github.com/resend/resend-go/v2"
)

// SendProviderLinked tells an account's owner that Google or GitHub was linked
// to it and, when it had one, that its password was removed (ADR auth): a
// password sign-up never proved the email, so the password may not be theirs.
func (s *Sender) SendProviderLinked(to, provider, appURL string, passwordRemoved bool) error {
	if s.client == nil {
		slog.Warn("email sending skipped: RESEND_API_KEY not set", "to", to)
		return nil
	}

	password := ""
	if passwordRemoved {
		password = fmt.Sprintf(`
<p>The password on the account was removed and every other session signed out, because anyone could have set it when signing up with this address. Sign in with %[1]s from now on, or <a href="%[2]s/forgot-password">set a new password</a>.</p>`, provider, appURL)
	}
	html := fmt.Sprintf(`
<p>Your Checkmeup account was just signed into with %s, and the two are now linked.</p>%s
<p>If this wasn't you, reply to this email.</p>
`, provider, password)

	_, err := s.client.Emails.Send(&resend.SendEmailRequest{
		From:    fromAddress,
		To:      []string{to},
		Subject: fmt.Sprintf("%s is now linked to your Checkmeup account", provider),
		Html:    html,
	})
	return err
}
