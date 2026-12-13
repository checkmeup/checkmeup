import type { ContentBlock } from '../types'

export const content: ContentBlock[] = [
  {
    type: 'p',
    text: 'Until now, trying Checkmeup meant making up one more password. Most people who try a developer tool already have a Google or GitHub account open in the next tab, and a password form is one more reason to close this one. This release adds both.',
  },
  {
    type: 'h2',
    text: 'Continue with Google or GitHub',
  },
  {
    type: 'p',
    text: 'The sign-in and sign-up pages now start with "Continue with Google" and "Continue with GitHub". Checkmeup asks either of them for one thing, your email address: no repositories, no contacts, no profile beyond it. The page says so under the buttons, because "Sign in with GitHub" on an unfamiliar site makes many developers wonder what it can read.',
  },
  {
    type: 'p',
    text: 'If you came from a free checker or picked a plan on the pricing page, that choice survives the trip to Google or GitHub and back: you land on your new SSL, domain or uptime monitor, or on the checkout for the plan, exactly as with the email form. A new account made this way sees the Terms and Privacy Policy once before the dashboard, the same agreement the email form asks for with its checkbox.',
  },
  {
    type: 'h2',
    text: 'Already have an account? Same account',
  },
  {
    type: 'p',
    text: "If the email Google or GitHub gives back is verified and matches a Checkmeup account, you're signed into that account, with its monitors, status pages and plan. There's no second account and no merge step.",
  },
  {
    type: 'p',
    text: "That match has a consequence worth explaining. Signing up with a password has never proved you own the email: Checkmeup doesn't send a confirmation link first. So anyone could have registered your address with a password before you ever showed up. When Google or GitHub proves the address is yours, I trust that over the password: linking removes the password, signs out every other session, and emails you that it happened. If you want a password back, \"Forgot password\" sets a new one.",
  },
  {
    type: 'p',
    text: 'An email Google or GitHub hasn\'t verified signs nobody in and creates nothing; the page tells you to verify it there first. Once linked, the account is found by the provider\'s own user ID, so changing your email at GitHub later doesn\'t lock you out.',
  },
  {
    type: 'h2',
    text: 'What I left out',
  },
  {
    type: 'ul',
    items: [
      'SSO and SAML for companies. Checkmeup is built for freelancers and small teams, and nobody has asked yet.',
      'Other providers, such as Microsoft, Apple or GitLab. I started with the two most developers already have open.',
      'A Settings page to link or unlink providers. Signing in with one links it; that is the whole interface for now.',
    ],
  },
  {
    type: 'h2',
    text: 'A sign-in page that remembers',
  },
  {
    type: 'p',
    text: 'Coming back after a month, you may not remember whether you used Google, GitHub or a password. The button you used last on this browser now comes first, marked "Last used". And if you try a password on an account that only ever used Google, the error says so instead of blaming your typing.',
  },
  {
    type: 'h2',
    text: 'Also this release',
  },
  {
    type: 'ul',
    items: [
      'A wrong password no longer drops the monitor or plan you arrived with. It used to send you to a bare sign-in page.',
      'If you cancel on the Google or GitHub screen, you go back to the page you started on, sign-up or sign-in, with your choice intact.',
      'Show and Hide on password fields, and inputs a size up on phones so iOS stops zooming into them.',
      'Errors are announced to screen readers, and Tab goes from Email straight to Password.',
      "Under the sign-up form, checkmeup.net's own uptime for the last 90 days, live: the same strip as on the home page.",
      'A "Back to home" link on the sign-in and sign-up pages, and links to Privacy and Terms under the form.',
    ],
  },
  {
    type: 'h2',
    text: 'Follow along',
  },
  {
    type: 'p',
    text: "I'll be watching how many new accounts come through Google and GitHub over the next month; if it's under a quarter, something in the flow still gets in the way, and I'll go looking. The code, and the decision record for how sign-in works, are public on GitHub.",
  },
  { type: 'signature', text: '— Andrew' },
]
