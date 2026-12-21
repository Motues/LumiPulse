<div align="center">
    <img src="./doc/images/logo.svg" width="84" height="84" alt="Lumi Pulse">
    <h1>Lumi Pulse</h1>
    <p><strong>A modern, minimal, lightweight status page system for service monitoring</strong></p>
    <p>
        <img src="https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white" alt="Go">
        <img src="https://img.shields.io/badge/Vue-4FC08D?logo=vue.js&logoColor=white" alt="Vue">
        <img src="https://img.shields.io/badge/Docker-2496ED?logo=docker&logoColor=white" alt="Docker">
    </p>
</div>

English | [简体中文](README.zh-CN.md)

LumiPulse automatically monitors the availability of backend API services and websites, shows service status (including SLA history) in real time on the frontend, and lets you publish operational announcements and manage maintenance windows.

> Note: This is still a development release and may contain bugs. A stable v1.0.0 is expected.

## Features

- **Service monitoring** — HTTP, TCP, and Ping checks with configurable check intervals and per-probe timeouts
- **Advanced HTTP probing** — Custom request method, headers, and body (for authenticated APIs and POST-only health checks), plus **expected status codes** (`200` / `200,301` / `200-299` / `2xx`) and **expected response keywords**, catching the "returns 200 but the body is an error page" case; headers and body are treated as sensitive and are never echoed back in the admin UI
- **HTTPS certificate monitoring** — Records the expiry time of HTTPS service certificates and sends tiered alerts at 30 / 7 days remaining; when multiple services trigger at once they are **merged into a single email**
- **Real-time status** — The public status page shows the status of every service in real time, including a 90-day uptime matrix, latency percentiles (P95 / P99), and a response-time heatmap (on mobile, a day is aggregated into 8 cells)
- **Service groups (aggregation)** — Put multiple services into one group; the home page shows the group as a **single entry** (status = most severe, uptime and latency weighted by probe count), and clicking to expand reveals each service in the group
- **Configurable public page content** — Choose per service what the public status page shows (uptime / response time, probe frequency, certificate expiry, latency chart, heatmap, history matrix); the admin dashboard always shows everything
- **Distinct colors during maintenance** — Failed probes inside a maintenance window and services under maintenance are shown in blue, distinct from real outages in red; no incident is created automatically during maintenance
- **Incident management** — Create incidents, post progress updates, assign impact levels, and link them to service status automatically; supports postmortems (root cause / remediation / document links) and per-incident public visibility
- **Maintenance planning** — Announce and display planned downtime, with daily / weekly / monthly recurrence
- **Monthly SLA reports / weekly summaries** — Monthly summaries of availability, incidents, and response times, with past months archived automatically for long-term retention; weekly digests are sent on a chosen weekday with week-over-week comparisons and can be delivered by email
- **Internationalization** — Both the public page and the admin dashboard support Chinese / English (automatically following the browser, manually switchable in the header); the language of RSS feeds and email templates is controlled by `LANG`
- **Dark mode** — Manual light/dark toggle with a persisted preference and no flash on first paint
- **API key authentication** — Supports session tokens and API keys; keys can have a **read-only / read-write scope** and a per-minute rate limit; high-risk operations such as deleting services, importing data, or changing the admin password can only be performed with a session login
- **Email notifications** — SMTP email notifications, including a test email
- **Email subscriptions** — Visitors can subscribe by email from the public status page and choose which services to follow; every email ends with a **signed unsubscribe link** (unsubscribe or change preferences)
- **Email management** — Admins can review sent emails and their delivery status (success / failure), filter by category (incident alert, recovery, escalation, maintenance, certificate, subscription, weekly report, monthly report, test, etc.), and inspect the plain-text body and failure reason; records are kept for 90 days by default
- **Alert silencing** — Cooldown windows suppress duplicate alerts while a service flaps, and quiet hours can be configured (at night, webhooks are still sent but emails are not)
- **Alert escalation** — When an incident stays unacknowledged for a configured duration, it is **notified again** (repeat reminders configurable); click "Unacknowledged" in the incident list to acknowledge it and stop escalation
- **Webhook notifications** — Slack / Discord / Telegram / generic webhook, with HMAC-SHA256 signing supported for the generic channel
- **Notification templates** — The subject and body of five notification types (incident / recovery / maintenance reminder / certificate expiry / alert escalation) can be customized in the admin UI, with variables such as `{{service}}`
- **Sharing and indexing** — The public page includes Open Graph / Twitter Card metadata and serves `robots.txt` and `sitemap.xml`
- **Status badges** — `GET /badge/:hash.svg` returns an SVG status badge that can be embedded directly in READMEs and docs sites
- **Monitoring logs** — View detailed health-check records, filterable by service and status

## Quick start

### Docker deployment

LumiPulse supports one-command deployment with Docker. Images are published to both Docker Hub and GitHub Container Registry.

```bash
# Using docker-compose (recommended)
curl -fsSLO https://raw.githubusercontent.com/Motues/lumipulse/main/docker-compose.yml
docker compose up -d

# Or run directly
docker run -d \
  --name lumipulse \
  -p 3000:3000 \
  -v momo-data:/app/data \
  motues/lumipulse:latest

# For intranet / GHCR acceleration, use the GitHub Container Registry address
# ghcr.io/motues/lumipulse:latest
```

After startup, visit `http://localhost:3000` for the public status page and `http://localhost:3000/login` for the login page. **The default username and password are both `lumi`; you will be asked to change them on first login.**

### Binary deployment

#### 1. Download the binary

Download the latest binary archive from [Releases](https://github.com/Motues/lumipulse/releases/latest) and pick the file for your system:

* **Linux**: `backend-linux-amd64.tar.gz`
* **Windows**: `backend-windows-amd64.zip`

On Linux, for example, you can use the bundled script to deploy:

```bash
wget https://github.com/Motues/lumipulse/releases/latest/download/backend-linux-amd64.tar.gz
tar -xzf backend-linux-amd64.tar.gz
./lumipulse-linux-amd64
```

#### 2. Configure environment variables

On first run a `./config/config.yaml` file is generated. Adjust it as needed using the environment variables below, and restart the service after changing it.

```bash
vim ./config/config.yaml
# Adjust environment variables as needed
# ./config/config.yaml
# PORT: 3000  # server port
```

| Option | Default | Description |
| --- | --- | --- |
| `PORT` | `3000` | Port the server listens on; can also be overridden by an environment variable of the same name |
| `INSECURE_SKIP_VERIFY` | `false` | Skip HTTPS certificate verification globally. Recommended off; enable it per self-signed service in the admin UI ("Service Management") instead |
| `HEARTBEAT_RETENTION_DAYS` | `30` | Days to keep raw heartbeat data; also the upper bound for the latency API's `days` parameter |
| `DAILY_RETENTION_DAYS` | `90` | Days to keep daily aggregate data; also the upper bound for the daily statistics API's `days` parameter |
| `EMAIL_LOG_RETENTION_DAYS` | `90` | Days to keep email delivery records (used by the admin "Email Management" page); expired records are cleaned up daily by the checker |
| `LANG` | `zh-CN` | Language of server-generated content (RSS / Atom feeds, alert emails, monthly report emails), either `zh-CN` or `en-US`. The frontend UI language can be switched in the top-right corner of the page and is not affected by this option |
| `MAX_PROBE_CONCURRENCY` | `8` | Maximum concurrent probes per round; increase it when monitoring many services |
| `MAINTENANCE_REMIND_MINUTES` | `30` | Minutes before a maintenance window starts to send a reminder; `0` disables reminders |
| `TRUSTED_PROXIES` | empty | Comma-separated IP / CIDR list of trusted reverse proxies, e.g. `127.0.0.1,172.16.0.0/12`. When empty, forwarding headers such as `X-Forwarded-For` are trusted from any source; when deployed behind nginx / Cloudflare, set the proxy ranges, otherwise clients can spoof their source IP to bypass login-failure bans and the IPs in the audit log cannot be trusted |

After startup, visit `http://localhost:3000` for the public status page and `http://localhost:3000/login` for the login page. **The default username and password are both `lumi`; you will be asked to change them on first login.**

## Documentation

* API reference: [doc/api.md](doc/api.md) (Chinese)
* Database design: [doc/data_table.md](doc/data_table.md) (Chinese)
* Backend development notes: [backend/README.md](backend/README.md)

> Made with ❤️ by [Motues](https://www.motues.top)
