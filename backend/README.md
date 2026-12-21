# LumiPulse Backend

English | [简体中文](README.zh-CN.md)

Backend service for the LumiPulse status monitoring system.

## Tech stack

- Go + Gin + SQLite

## Development

```bash
go run main.go
```

## Build

```bash
go build -o lumipluse-backend main.go
```

## Configuration

The configuration file lives at `config/config.yaml`:

```yaml
PORT: 17171
# Skip HTTPS certificate verification globally (default false).
# Recommended off; enable it per self-signed service in the admin UI ("Service Management") instead.
INSECURE_SKIP_VERIFY: false
# Days to keep raw heartbeat data; also the upper bound for the latency API's days parameter (default 30)
HEARTBEAT_RETENTION_DAYS: 30
# Days to keep daily aggregate data; also the upper bound for the daily statistics API's days parameter (default 90)
DAILY_RETENTION_DAYS: 90
# Days to keep email delivery records (admin "Email Management", default 90); expired records are cleaned up daily by the checker
EMAIL_LOG_RETENTION_DAYS: 90
# Language of server-generated content (RSS / Atom feeds, alert emails, monthly SLA report emails,
# incidents and updates auto-created by the checker): zh-CN (default) or en-US.
# The frontend UI language is decided by the browser and is not affected by this option.
LANG: zh-CN
# Maximum concurrent probes per round (default 8, max 64). Increase it when monitoring many services that time out together.
MAX_PROBE_CONCURRENCY: 8
# How many minutes before a maintenance window starts to send a reminder (default 30); 0 disables reminders.
# Reminders are sent by email and webhook (event type maintenance).
MAINTENANCE_REMIND_MINUTES: 30
```

The port can be overridden with the `PORT` environment variable.

Per-probe timeouts are no longer hard-coded: each service can set
`timeout_seconds` in the admin UI ("Service Management") (1–300 seconds; empty / 0 uses the default of 10 seconds), so slow APIs are not falsely marked down.

## Subscriber notifications and unsubscribe

Subscriptions submitted on the public status page take effect **immediately** (no double opt-in). On incident / recovery, notifications are delivered according to each subscriber's selected service list in addition to `notify_emails`: an empty subscription list means all services (including services added later).

Every subscriber email ends with an unsubscribe / preferences link: `<site_url>/unsubscribe?email=...&token=...`.
The token is `HMAC-SHA256(unsubscribe_secret, lowercase email)`; the secret is generated automatically on first use and stored in the database,
so links cannot be guessed and cannot be used to unsubscribe someone else's email address. The unsubscribe page lets you unsubscribe in one click or adjust the subscribed services.
When `site_url` is not configured, it falls back to the first origin in `allow_origin`; if both are empty, the email has no unsubscribe section.

## Report emails (monthly / weekly)

Configured in the admin "Notification Management" page; toggles and recipients are stored in the database:

- **Monthly SLA report**: when a new month is detected, sends the report for the previous calendar month.
- **Weekly summary**: on the selected weekday (default Monday), sends a summary of the "previous 7 days" in the same layout as the monthly report,
  with a week-over-week comparison.

Both are driven by the checker's daily task (`handler.SendScheduledReportsIfDue`); each records a dedup marker,
so a restart on the same day does not resend them. The report language is controlled by `sla_report_language`; when empty it follows `LANG`.

## Email delivery records

All emails (alerts / recovery / escalation / maintenance reminders / certificate expiry / subscriber notifications / weekly reports / monthly reports / test emails)
write a record to the `EmailLog` table after delivery. The admin "Email Management" page filters by business category and shows status,
recipient, subject, plain-text body, and failure reason. Category and related information are passed via `utils.MailMeta`
(see `pkg/utils/email_log.go`); the persistence hook is injected by `main.go`, and `utils` does not depend on the repository layer directly.

- The body keeps only the plain-text version, up to 4000 characters (HTML emails are converted to plain text before storing);
- Retention is controlled by `EMAIL_LOG_RETENTION_DAYS` (default 90); the checker cleans up expired records daily;
- A failed write of an email record is only logged and does not affect sending itself.

## Alert silencing and quiet hours

Alert policies are configured in the admin "Notification Management → Alert Silencing & Quiet Hours" page (stored in the database, effective immediately, no restart required):

- **Cooldown window** (`alert_cooldown_minutes`): the same service is notified only once per window, suppressing repeated alerts while a service flaps around the threshold.
  Incidents are still created, just not re-notified.
- **Quiet hours** (`quiet_hours_start` / `quiet_hours_end`, Beijing time, may span midnight): no alert emails (incident or recovery) are sent during this period;
  webhooks are still delivered; the `critical` level bypasses quiet hours. Maintenance windows and certificate expiry reminders are one-off notifications and are not affected by quiet hours.

## Notification templates

"Notification Management → Notification Templates" lets you customize the subject and body for four notification types (incident / recovery / maintenance reminder / certificate expiry);
empty fields fall back to the built-in Chinese / English text. Variables are written as `{{service}}`, `{{duration}}`, and so on; see the "Notification templates" section of
`doc/api.md` for the supported variables — they are also shown in the variable reference on the settings page.

Implementation notes: templates are **plain text** (see `RenderTemplate` in `i18n/template.go`); when written to email, HTML escaping and line-break handling are applied (`utils.textToHTML`),
so the same template can be used for the email body and verbatim as the webhook `message`, and variable values cannot break the email structure. Email and webhook share the same rendered result.

## API key permissions

Session tokens (`/admin/login`) represent the admin themselves and are unrestricted; API keys are restricted on two layers:

1. **Scope** `scope`: `read` (default, only GET/HEAD/OPTIONS allowed) or `write`. Empty at creation is treated as `read`;
   legacy keys are migrated to `read`; integrations that need writes should switch to `write` in "API Key Management".
2. **Rate limit** `rate_limit_per_minute`: maximum requests per minute (0 = unlimited); exceeding it returns 429 + `Retry-After: 60`.
   Rate-limit state is kept in memory only (per key per minute within the process) and resets on restart.

In addition, three high-risk operations — **deleting a service / importing and overwriting data / changing the admin account** — never accept API keys
(403 is returned) and can only be called with a session login — a leaked key usually has a much larger blast radius than a leaked session.

## HTTPS certificate expiry monitoring

When an HTTPS service probe succeeds, the peer leaf certificate's `NotAfter` is read and stored in `Service.cert_expires_at`;
both the public status page and the admin service detail show the expiry time and remaining days. Notifications are sent once when fewer than 30 days / 7 days
remain (including already expired) (email + webhook `cert_expiring`); the same tier is not reminded again, and counting restarts after the certificate is renewed.
Plain HTTP services and TCP probes do not take part (the latter would need an extra TLS handshake).

Certificate reminder **emails** are merged in a 5-minute aggregation window: when multiple services trigger within the window, only one email is sent (subject
"N services' certificates are expiring soon", body is the concatenation of each service's rendered template), avoiding a pile of near-identical emails during mass renewals;
with only one reminder it is still sent as the original single-service email (likewise waiting for the window to end, up to 5 minutes of delay).
Webhooks are not merged and are still pushed per service. The aggregation buffer is in memory only; pending reminders are sent immediately on process exit.

## Endpoints

- `GET /api/v1/health` — liveness, only indicates that the process is alive
- `GET /api/v1/ready` — readiness, checks database connectivity and returns 503 when unavailable
- `GET /badge/:hash.svg` — public status badge (no authentication, `Cache-Control: public, max-age=60`)
- `GET /api/v1/services/:hash/latency-heatmap?days=7` — response-time heatmap aggregated by "date × hour"

On `SIGINT` / `SIGTERM` the service shuts down: it first stops accepting new requests and waits for in-flight requests to finish,
then stops the checker and closes the database connection.

The database connection enables WAL and `busy_timeout`, so the checker and the API can read and write concurrently; when backing up,
include `data.db-wal` / `data.db-shm` as well, or run a checkpoint first.

## API documentation

See [doc/api.md](../doc/api.md) (Chinese).
