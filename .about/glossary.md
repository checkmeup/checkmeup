# Checkmeup glossary

Checkmeup is a developer monitoring platform: cron, uptime, SSL, domain expiry, port and DNS monitors with alerts and status pages.

**Article**:
An evergreen blog post explaining one topic, such as a monitor type. It is listed on the blog and indexed by search engines.
_In code_: `kind: 'article'`

**Release note**:
A blog post announcing what one version shipped. It is listed on the Changelog, not the blog, and kept out of search indexes.
_In code_: `kind: 'release'`

**Changelog**:
The single public page that lists every Release note, newest first, each under its own anchor.

**Project**:
A named group of monitors in an org, usually one per client. A monitor belongs to at most one project; deleting a project leaves its monitors ungrouped. Not a workspace: channels, status pages and API keys stay org-wide.
_In code_: `projects`, `project_id`

**Fallback email**:
The alert email sent to every user in the org when a monitor has no enabled channel attached, or none of its channels delivered the alert. For an SMS that was the only delivery, it goes out when Twilio's status callback reports a failure.
_In code_: `dispatchFallbackEmail`

**Expiry warning**:
The reminder an SSL or domain monitor sends once, per expiry cycle, at each of its three thresholds in days before expiry (a preset: 30, 14 and 7; 14, 7 and 3; or 7, 3 and 1). A scheduled reminder, not an alert on a failure: the alert limit and alert filter don't apply to it, and the monitor reads as expiring soon from the first threshold. Not the alert that a certificate or domain has expired.
_In code_: `expiry_thresholds`; `alerted_30d`, `alerted_14d` and `alerted_7d` mark the first, second and third threshold warned, whatever its days
