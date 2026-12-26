# Server Monitor

[中文](README.md)

Web-based server monitoring platform with real-time SSH terminal.

---

## Live Site

- 🌐 [Public Probe / Service Status](http://svr.hmchxd.com/status)

The public probe refreshes every 10 seconds and displays real names, manually configured public locations, tags, availability, and rounded health metrics for servers marked “Show on public status page.” New servers are public by default; turn off “Show on public status page” in the create or edit form to keep them private. Servers can be searched by name. Connection fields (IP addresses / hostnames, ports, and SSH users), credentials, notes, and database IDs remain omitted.

> **Security note:** Management features handle login tokens and SSH credentials. Use them only after the domain has a valid HTTPS certificate and HTTP is forcibly redirected to HTTPS. The link above points only to the public status page.

---

## Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go + Gin + PostgreSQL |
| Frontend | React 19 + TypeScript + Vite + Ant Design |
| Real-time | WebSocket (SSH Terminal) |
| State Management | Zustand |
| Charts | Recharts |
| Containerization | Docker + Docker Compose |
| CI/CD | GitHub Actions -> GitHub Container Registry |

---

## Features

| Area | Capabilities | Screenshots |
|---|---|---|
| Server dashboard | Remembered card / list views, search, tag and online / offline / awaiting-data filters; shortcuts for alerts, high resource usage and expiry within 30 days; CPU / memory / disk / uptime / expiry sorting | [Server cards](docs/screenshots/web/en/dashboard.webp) · [List and batch selection](docs/screenshots/web/en/batch.webp) |
| Overview stats | Collection states, average CPU and memory, online memory / disk capacity and combined network rates, valid sample coverage, monthly-normalized and currency-converted spend | [Overview metrics](docs/screenshots/web/en/overview.webp) |
| Server detail | Resource stat tiles, adaptive and theme-aware charts for CPU / memory / network / disk I/O / load / latency, range presets and custom windows, and CSV export of the charted window | [Historical charts](docs/screenshots/web/en/server-detail.webp) |
| Alert center | Threshold rules and an alert timeline, Telegram / WeCom / DingTalk / SMTP email / Webhook channels, test sends, delivery history and retries | [Alert timeline](docs/screenshots/web/en/alerts.webp) · [Threshold rules](docs/screenshots/web/en/alert-rules.webp) · [Notification channels](docs/screenshots/web/en/notification-channels.webp) · [Delivery history](docs/screenshots/web/en/notifications.webp) |
| Batch operations | Multi-select servers to add/remove tags, delete, export an inventory CSV, or run one command across up to 50 hosts with per-host results | [List and batch selection](docs/screenshots/web/en/batch.webp) |
| Process management | Live process table on the detail page, sortable by PID / user / CPU / memory / RSS / uptime, with search, pausable auto-refresh, and terminate (SIGTERM / SIGKILL) | [Process table](docs/screenshots/web/en/processes.webp) |
| Availability | Observed availability over 24h / 7d / 30d, a 30-day daily strip and outage log, a fleet-wide mean on the overview, and a 30-day SLA figure on the public status page | [Availability and outages](docs/screenshots/web/en/availability.webp) |
| Services & ports | systemd unit list (failures first) with start/stop/restart/reload, plus a listening-port table that classifies each bind by who can reach it | [Services](docs/screenshots/web/en/services.webp) · [Listening ports](docs/screenshots/web/en/ports.webp) |
| Operations | Web SSH terminal, Docker container management (start / stop / logs / interactive shell, CPU / memory / disk usage), shared SSH credential store, per-server notes | [SSH terminal](docs/screenshots/web/en/ssh-terminal.webp) · [Docker containers](docs/screenshots/web/en/docker.webp) · [SSH credentials](docs/screenshots/web/en/credentials.webp) |
| Agent access | Outbound Linux / Windows connections with terminal, file and host-management operations; enrollment, upgrades, revocation and uninstall | [Agent status](docs/screenshots/web/en/agent.webp) |
| Network quality | Panel or assigned-host probe sources, independent ICMP packet counts, loss/RTT history and comparison across sources | [Network trends](docs/screenshots/web/en/network.webp) |
| Log inspection | Journal time/unit/priority/literal-text queries, Docker stdout/stderr, cancellable cursor polling, and contextual incident/service links | [Host logs](docs/screenshots/web/en/logs.webp) |
| Configuration backups | Password-encrypted export and previewed restore, optional secrets, remapped cross-instance relationships, private and paused imports | [Backup and restore preview](docs/screenshots/web/en/backups.webp) |
| AI assistant | Account-wide monitoring analysis, historical trends and alert-rule management; multiple providers and CPA gateways, model discovery, Markdown, three approval levels, Skills and MCP HTTP plugins | [AI analysis](docs/screenshots/web/en/ai.webp) · [Model providers](docs/screenshots/web/en/ai-providers.webp) |
| Account security | Change your password and sign every other device out at once | [Account security settings](docs/screenshots/web/en/account-security.webp) · [Login history](docs/screenshots/web/en/login-history.webp) · [Expired session prompt](docs/screenshots/web/en/session-expired.webp) |
| Public status page | Per-server visibility, real names and health metrics; packet loss comes from actual local probes and remains unknown without samples | [Public status page](docs/screenshots/web/en/public-status.webp) |
| File management | Browse host or container directories, edit UTF-8 text, and upload or download files | [File browser](docs/screenshots/web/en/file-browser.webp) · [Text editor](docs/screenshots/web/en/files.webp) |
| Automatic expiry updates | Extend expiry dates for eligible online hosts based on observed availability, with per-server controls | [Automatic expiry settings](docs/screenshots/web/en/expiry-renewal.webp) |

### Agent access, network checks, logs and backups

The AI assistant uses your configured model and existing SSH/Agent account to manage one selected server. Tasks run in the background with history, cancellation and revision-checked file backups. Standard mode requests approval for risky actions; read-only and fully automatic modes are also available. Tasks can use selected Markdown Skills and MCP HTTP plugins. See the [AI assistant guide (Chinese)](docs/ai.md).

Choose SSH or “Install Agent” when adding a server. The outbound Agent supports Linux and Windows on amd64/arm64, with terminal, file and host-management operations running under its service identity: root on Linux and LocalSystem on Windows by default. It needs no uploaded SSH password or private key. Host tools and OS permissions still apply; the system-journal viewer currently supports Linux journald rather than Windows event logs. Enrollment requires an HTTPS panel with a valid certificate. See the [Agent installation and maintenance guide (Chinese)](docs/agent.md).

Network checks run independently every minute between explicitly selected servers owned by the account, or from the panel host. Loss is computed from actual sent/received packet counts; failed execution and unknown measurements are not reported as 100% loss. The log viewer provides bounded journal queries and both Docker output streams, cancellable cursor polling, and incident links with a ±10-minute window. See [network checks and log inspection](docs/network-logs.md).

Backups encrypt account configuration with a separate password and can optionally include SSH credentials and notification secrets. Restore previews the file, remaps relationships into new records, and keeps imported servers private with monitoring, expiry automation, alerts, channels and network checks paused. Agents must enroll again. See [configuration backup and restore (Chinese)](docs/backups.md).

The Notifications page manages Telegram, WeCom, DingTalk, SMTP email and generic Webhook channels, with test sends and delivery history. Rules can select multiple channels. See [notification setup and delivery semantics (Chinese)](docs/notifications.md).

### File Management and Automatic Docker Loading

The web client now loads container information automatically when opening Docker. The Files page provides host/SFTP and running Linux-container directory browsing, UTF-8 text editing, and uploads/downloads. See [file management setup and limits (Chinese)](docs/web-files.md) for supported environments, size limits, API details and reverse-proxy configuration.

### Web overview data

- **Awaiting data** means no valid sample timestamp exists; **offline** means a historical sample exists but is at least two minutes old. Awaiting data does not imply reachability; existing alert rules still determine offline alerts.
- CPU / memory averages use valid online readings. Capacity totals use summed usage divided by summed capacity, with sample coverage shown for each resource. Unknown capacity displays “—”.
- Offline hosts retain resource percentages labeled with the historical sample time; live network / disk rates display “—”. Resource sorting prioritizes valid current readings.
- Resource shortcuts select online CPU, memory or disk usage ≥ 90%; expiry includes already expired hosts. These shortcuts combine with search, tags and collection status, with a clear-all action.

### Automatic expiry updates

Every ten minutes the backend checks hosts whose expiry is **more than ten days** overdue. A host that is currently online and has **at least 99% observed availability over a complete 24-hour window** gets one calendar month added to its previous expiry date. Month arithmetic uses `Asia/Shanghai` by default and clamps month-end dates (January 31 becomes February 28/29). This updates the expiry tracked by the panel.

Incomplete history, current collection failures, and offline hosts are excluded. Changes and evidence commit atomically, with persisted protection against duplicate renewals after restarts or across instances. If a very old date remains more than ten days overdue after one month, it is not repeatedly advanced; correct the base date manually. Disable automation per server in its edit form, set `AUTO_RENEW_EXPIRY=false` to disable it globally, or use `EXPIRY_TIMEZONE` to select another calendar zone. Stale edit forms report an expiry conflict instead of overwriting an automatic update.

### Alerting

Rules are evaluated by a dedicated backend loop (every 30s by default, `ALERT_INTERVAL`) that reads only the latest samples already in the database -- it never opens extra connections to monitored hosts.

- **Metrics**: CPU, memory and disk usage (%), 1-minute load, network latency (ms), and host offline.
- **Sustained duration**: a threshold must hold for the configured window before an alert opens, so transient spikes don't page you. Offline rules never fire sooner than 2 minutes, matching the dashboard's online window.
- **Scope**: target one server, or leave it empty to cover every server you own, including ones added later.
- **Notifications**: firing and recovery can be delivered to the rule's selected Telegram, WeCom, DingTalk, SMTP or Webhook channels. Existing direct Webhook URLs remain supported. Test channels and inspect delivery results in the Notifications page; see [channel setup](docs/notifications.md) and [API payloads](docs/API.md).
- **Durable state**: event transitions and pending webhook deliveries commit together. Failed deliveries retry with backoff after restarts, in order per rule/host. A lost response can cause redelivery; the stable `X-Server-Monitor-Delivery` header lets receivers deduplicate. If a host disappears for good, threshold alerts resolve instead of hanging open forever.

### Availability

Availability is **observed**: the share of expected metric samples that actually landed in the database. It measures "could we see this host", not the host's own uptime counter -- if the panel or its database was down, that stretch counts against every server. The UI states this basis rather than implying otherwise.

- **Three windows**: 24h and 7d read the one-minute rollup; 30d reads the fifteen-minute one (the minute tier only retains 30 days, and scanning it per server is roughly 20x the index work for precision that is invisible at a month's scale).
- **New hosts are not blamed for their own absence**: each window's start is clamped to the server's creation time, and the UI says the measured span is shorter than the label. A window that has not yet covered a whole bucket shows an em dash rather than 0%.
- **No permanent one-bucket deficit**: each window ends on its tier's bucket boundary. The bucket still being filled has not been rolled up yet, and counting it as expected would keep every healthy host just below 100% forever.
- **Daily strip**: 30 days, colour-coded, counted from the same tier as the 30-day figure beside it so the two agree. A fully-down day produces no rows at all and is filled in explicitly instead of vanishing from the chart. Bars are fixed height and carry their value in colour alone -- scaling by availability would make a 0% day a zero-height, i.e. invisible, bar. Days before the server existed are hatched, which must not look like "down all day".
- **Outage log**: derived from gaps of more than two minutes between consecutive buckets, capped at the 50 most recent, with an unrecovered one flagged as ongoing. A host that has never reported shows "no history yet" rather than "no outages" -- there is no sample to anchor an outage to.

---

### Services and ports

Two new tabs on the detail page. Both reuse the existing SSH connection cache, so polling costs a session rather than a handshake.

**Services**

- **Reading**: `systemctl list-units` first, then a second `list-unit-files` call for the boot disposition. Hosts without systemd — most containers, anything still on sysvinit — fall back to `service --status-all`.
- **Three distinct "cannot ask" cases**: no systemd installed, systemd installed but unreachable by this SSH user, and no service manager at all. Each says something different. Notably, on a systemd host the init scripts are **not** used as a fallback: read without privilege they report a serving nginx as stopped, and confidently wrong data is worse than admitting we could not ask.
- **Ordering**: failed → running → activating → the rest, alphabetical within each group. Capped at 500, so whatever gets truncated is the least interesting.
- **State**: the `sub` state rides alongside `active` (running / exited / dead) — it is the field that separates a one-shot that finished from a daemon that died. An empty boot disposition renders as `—`, never as "disabled".
- **Control**: start / stop / restart / reload, spelled out as words rather than icons. Restart and reload are both "circular arrow" glyphs at that size, and picking the wrong one is not harmless: a restart drops every connection the service is holding. `reload` earns its own verb precisely because it does not; Windows has no equivalent, so it is refused there rather than quietly downgraded to a restart.
- **No privilege escalation**: commands run as the configured SSH user with no sudo attempt, and the host's own refusal is shown verbatim. Unit names are checked against a strict allow-list — before a connection is opened — and any shell metacharacter is rejected.

**Ports**

- **Reading**: `ss -tulnp`, falling back to `netstat -tulnp`. The formats differ enough to need separate parsers: UDP sockets are `UNCONN` rather than `LISTEN` under ss, so filtering on the literal word drops every UDP listener, and netstat's program column holds a process title truncated to the column width (sshd shows up as `sshd: /usr/sbin`).
- **Exposure**: derived from the bind address and colour-coded — a wildcard bind (`0.0.0.0` / `::`) is flagged public with its own notice, RFC1918 and link-local are private, `127.0.0.0/8` and `::1` are loopback. This is the point of the page: it answers who can actually reach the port.
- Well-known ports show a service name (22 → ssh, 5432 → postgres). Blank process attribution means the SSH user may not see the owner, not that the socket has none.

---

### Batch operations

Enter multi-select from the dashboard toolbar; both the card and list views become selectable and an action bar slides up.

- **Bulk tags / delete / inventory export**: adding tags is idempotent; deleting cascades to metric history, alert events and tag links; the exported inventory contains no secrets (the API never returns them).
- **Bulk command execution**: up to 50 hosts, 8 at a time, 60s and 64 KB per host. The confirmation dialog lists the exact command and every target; commands must be a single line, and patterns like `rm -rf`, `reboot` or writing to a block device raise an extra warning.
- Each host reports its own exit status and combined output (stdout + stderr) — **one failure does not stop the rest**. Commands run as the configured SSH user with no privilege escalation.

---

## Security Design

### Password Security

- User passwords are hashed with **bcrypt** (cost factor 12) -- plaintext passwords cannot be recovered even if the database is compromised
- Minimum 6 characters for passwords, 3-64 characters for usernames to prevent weak credentials

### SSH Credential Encryption

- All SSH passwords and keys are encrypted with **AES-256-GCM** before being written to the database
- The encryption key is stored separately from the database (injected via the `ENCRYPTION_KEY` environment variable) -- credentials cannot be decrypted even if the database is leaked
- AES-256-GCM provides authenticated encryption, ensuring both confidentiality and integrity

### Authentication & Authorization

- Stateless authentication based on **JWT (HS256)** with a 72-hour token expiry
- **Changing a password revokes old sessions and closes their SSH/Docker terminals**. Tokens require `exp`, `iat`, and an exact database `session_version`, including password changes within the same second. The initiating page receives a new token.
- SSH requires a host public key verified through a trusted channel, including Windows password authentication. See the [deployment migration guide](docs/web-deployment.md).
- All API requests are authenticated via Bearer Token; WebSocket connections carry the token in a subprotocol to keep it out of URLs and access logs
- All protected management API queries are strictly filtered by `user_id` for tenant isolation; the public probe uses a separate minimal data model that publishes real server names and health metrics while omitting connection details, credentials, notes, and database IDs

### API Protection

- Login and registration endpoints are protected by **token bucket rate limiting** (5 requests/min/IP) to prevent brute-force attacks and abuse
- Registration is open by default; once your accounts exist, set `ALLOW_REGISTRATION=false` to close signup — `POST /api/auth/register` then answers 403
- Request parameters are automatically validated via struct binding to prevent malformed input
- Configurable CORS whitelist to restrict cross-origin request sources
- Alert webhooks **reject private targets by default**: URLs resolving to loopback / RFC1918 / link-local / CGNAT addresses are refused at save time and redirects are never followed, so the alerting pipeline can't be used as an SSRF probe into the server's private network (opt out with `ALLOW_PRIVATE_WEBHOOKS=true`). The webhook self-test endpoint is additionally rate limited to 6 requests/min/IP

### Transport Security

- TLS/HTTPS support (configurable certificate and private key files)
- HTTPS via reverse proxy (Nginx) is recommended for production

### Deployment Security

- Docker images are based on **minimal Alpine Linux builds** to reduce the attack surface
- The backend container process runs as a **non-root user**; only the `ping` binary carries `CAP_NET_RAW` for latency probes
- Application secrets are kept in the server's mode-0600 `shared/.env`; GitHub Secrets contain only the deployment identity, host fingerprint and image registry credentials
- Database uses `ON DELETE CASCADE` foreign key constraints to ensure data consistency

---

## Repository Layout

| Directory | Contents |
|---|---|
| `web/` | The web app: `backend/` (Go + Gin), `frontend/` (React) and `docker-compose.yml`, built into images and deployed by GitHub Actions |
| `macos/` | Native macOS client (SwiftUI, fully local, no server needed) |
| `windows/` | Native Windows client (.NET 10 + WPF). Plan and kick-off notes in [`windows/PLAN.md`](windows/PLAN.md) |
| `docs/` | API reference [`API.md`](docs/API.md) and screenshots |

Each client has its own workflow: a change under `web/` deploys the web app, a change under `macos/` or `windows/` only builds that app.

## Native Clients

`macos/` is a fully local SwiftUI menu bar app that does not depend on this project's server: it connects to your hosts over the system `ssh` (Linux and Windows hosts), keeps history in a local SQLite file, and mirrors the SwiftServer layout — dashboard, machine status cards, Docker, SFTP, terminal, snippets, vnStat traffic — while polling and alerting from the menu bar. Build, test and packaging notes are in [`macos/README.md`](macos/README.md).

`windows/` is the feature-equivalent Windows client, equally local and tray-resident. It is at the planning stage; decisions, phases and kick-off notes are in [`windows/PLAN.md`](windows/PLAN.md).

---

## Quick Start

```bash
# Backend
cd web/backend
cp .env.example .env   # edit with your config
go run ./cmd/server

# Frontend
cd web/frontend
npm install && npm run dev
```

---

## Deployment

The project uses GitHub Actions to automatically build Docker images and deploy to the server. Push to the `main` branch or manually trigger the workflow.

Releases run backend tests and browser smoke tests before deployment, deploy the exact SHA, verify production readiness/pages, and roll back on failure. Production settings live in `/opt/server-monitor/shared/.env`; an existing `web/.env` is imported once and never overwritten. **New installations must provision shared/.env first.** Database credentials, JWT/encryption keys and runtime switches are no longer rewritten from GitHub Secrets. See [release operations and rollback (Chinese)](docs/web-deployment.md).

### Prerequisites

- Server with Docker and Docker Compose installed
- PostgreSQL database configured
- Domain name resolved to the server IP

### Configure GitHub Secrets

Add the following secrets in **Settings -> Secrets and variables -> actions**:

| Secret | Description | Example |
|---|---|---|
| `DEPLOY_HOST` | Server IP or domain | `1.2.3.4` |
| `DEPLOY_USER` | SSH login username | `root` |
| `DEPLOY_KEY` | Dedicated deployment SSH private key | - |
| `DEPLOY_HOST_FINGERPRINT` | SSH host fingerprint verified through a trusted channel | `SHA256:...` |
| `DOMAIN` | Website domain name | `svr.hmchxd.com` |
| `GHCR_PAT` | GitHub personal access token (read:packages scope) | See note below |

> `GITHUB_TOKEN` is automatically provided by GitHub -- no manual configuration needed.
>
> **GHCR_PAT note**: The deploy server needs to pull private images from GitHub Container Registry. Create a Personal Access Token (classic) at [GitHub Settings → Tokens](https://github.com/settings/tokens) with `read:packages` scope, and add the generated token to this secret.

---

## Screenshots

Screenshots show the running web app with demo servers and sample data. Click an image to view it at full size.

<details open>
<summary>Fleet overview</summary>

| Server cards | Overview metrics |
| :---: | :---: |
| [![Server cards and status filters](docs/screenshots/web/en/dashboard.webp)](docs/screenshots/web/en/dashboard.webp) | [![Fleet resource totals, sample coverage, and monthly spend](docs/screenshots/web/en/overview.webp)](docs/screenshots/web/en/overview.webp) |

| Historical charts | Availability and outages |
| :---: | :---: |
| [![Server resource metrics and historical charts](docs/screenshots/web/en/server-detail.webp)](docs/screenshots/web/en/server-detail.webp) | [![24-hour, 7-day, and 30-day availability and outage history](docs/screenshots/web/en/availability.webp)](docs/screenshots/web/en/availability.webp) |

| List and batch selection | Automatic expiry settings |
| :---: | :---: |
| [![Batch actions after selecting multiple servers in list view](docs/screenshots/web/en/batch.webp)](docs/screenshots/web/en/batch.webp) | [![Automatic expiry extension and visibility controls in the server edit form](docs/screenshots/web/en/expiry-renewal.webp)](docs/screenshots/web/en/expiry-renewal.webp) |

</details>

<details>
<summary>Alerts and notifications</summary>

| Alert timeline | Threshold rules |
| :---: | :---: |
| [![Active alerts and threshold events](docs/screenshots/web/en/alerts.webp)](docs/screenshots/web/en/alerts.webp) | [![Alert rules with metric, threshold, and duration](docs/screenshots/web/en/alert-rules.webp)](docs/screenshots/web/en/alert-rules.webp) |

| Notification channels | Delivery history |
| :---: | :---: |
| [![Telegram, email, and Webhook channel settings](docs/screenshots/web/en/notification-channels.webp)](docs/screenshots/web/en/notification-channels.webp) | [![Delivery status, attempts, and retry controls](docs/screenshots/web/en/notifications.webp)](docs/screenshots/web/en/notifications.webp) |

</details>

<details>
<summary>Host and container operations</summary>

| Process table | Services |
| :---: | :---: |
| [![Live process table with sorting, search, and controls](docs/screenshots/web/en/processes.webp)](docs/screenshots/web/en/processes.webp) | [![systemd unit states and start, stop, restart, and reload controls](docs/screenshots/web/en/services.webp)](docs/screenshots/web/en/services.webp) |

| Listening ports | Agent status |
| :---: | :---: |
| [![Listening addresses, processes, and exposure](docs/screenshots/web/en/ports.webp)](docs/screenshots/web/en/ports.webp) | [![Connected Windows Agent with version, runtime identity, and management controls](docs/screenshots/web/en/agent.webp)](docs/screenshots/web/en/agent.webp) |

| Docker containers | SSH terminal |
| :---: | :---: |
| [![Container status, resource usage, and maintenance actions](docs/screenshots/web/en/docker.webp)](docs/screenshots/web/en/docker.webp) | [![Browser SSH terminal showing command output](docs/screenshots/web/en/ssh-terminal.webp)](docs/screenshots/web/en/ssh-terminal.webp) |

| SSH credentials |
| :---: |
| [![Reusable SSH credentials shared across servers](docs/screenshots/web/en/credentials.webp)](docs/screenshots/web/en/credentials.webp) |

</details>

<details>
<summary>Network and logs</summary>

| Network trends | Host logs |
| :---: | :---: |
| [![Latency and packet-loss comparison across probe sources](docs/screenshots/web/en/network.webp)](docs/screenshots/web/en/network.webp) | [![journald entries filtered by service and time range](docs/screenshots/web/en/logs.webp)](docs/screenshots/web/en/logs.webp) |

</details>

<details>
<summary>Files and backups</summary>

| File browser | Text editor |
| :---: | :---: |
| [![Host file list, path, and upload and download controls](docs/screenshots/web/en/file-browser.webp)](docs/screenshots/web/en/file-browser.webp) | [![YAML editor in file management](docs/screenshots/web/en/files.webp)](docs/screenshots/web/en/files.webp) |

| Backup and restore preview |
| :---: |
| [![Encrypted configuration backup and pre-restore inventory preview](docs/screenshots/web/en/backups.webp)](docs/screenshots/web/en/backups.webp) |

</details>

<details>
<summary>AI assistant and account</summary>

| AI analysis | Model providers |
| :---: | :---: |
| [![AI fleet health review with conversation history and follow-up input](docs/screenshots/web/en/ai.webp)](docs/screenshots/web/en/ai.webp) | [![AI model provider settings](docs/screenshots/web/en/ai-providers.webp)](docs/screenshots/web/en/ai-providers.webp) |

| Account security settings | Login history |
| :---: | :---: |
| [![Account settings for changing a password and revoking other sessions](docs/screenshots/web/en/account-security.webp)](docs/screenshots/web/en/account-security.webp) | [![Successful and failed sign-in attempts](docs/screenshots/web/en/login-history.webp)](docs/screenshots/web/en/login-history.webp) |

| Expired session prompt |
| :---: |
| [![Expired session notice on the sign-in page](docs/screenshots/web/en/session-expired.webp)](docs/screenshots/web/en/session-expired.webp) |

</details>

<details>
<summary>Public status page</summary>

| Public status page |
| :---: |
| [![Public probe overview, server health, and availability](docs/screenshots/web/en/public-status.webp)](docs/screenshots/web/en/public-status.webp) |

</details>

---

## TODO

- [x] **CI/CD Integration** -- GitHub Actions auto lint / build / test / deploy
- [x] **Edit Server Info** -- Support editing host / port / SSH credentials for existing servers
- [x] **Login History** -- Show last login IP, time, and location as a notification after login
- [x] **Docker Management** -- View Docker container list, status, CPU, memory and disk usage on the server detail page
- [x] **SSH Key Management** -- Manage SSH keys independently (create, name, associate with servers)
- [x] **SSH Credential Management** -- Manage reusable SSH usernames and passwords
- [x] **Account Settings** -- Change your password from Settings; other sessions are revoked immediately
- [x] **Server Groups / Batch Operations** -- Tags already cover grouping, so this landed as batch actions: bulk tagging, bulk delete, bulk command execution, inventory export
- [x] **Availability Stats** -- Observed 24h / 7d / 30d availability, daily strip and outage log, see below
- [x] **Service Management / Port Audit** -- systemd unit listing and control, listening ports with exposure classification, see below
- [x] **Process List** -- Live process table on the detail page, sortable by CPU / memory / PID / uptime, with search and terminate
- [x] **Disk Usage** -- Show current disk usage on detail page
- [x] **Alert Notifications** -- Threshold rules (CPU / memory / disk / load / latency / offline) with webhook delivery, see below
- [x] **Public Probe** -- Public status page and minimal status API with real server names and health metrics; connection details, credentials, notes, and database IDs remain hidden
