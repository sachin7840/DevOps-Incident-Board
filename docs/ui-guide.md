# Dashboard UI Overview

The web interface is served on `/` (default port `8080`) and styled in `web/static/css/style.css` using a dark slate theme (`#090d16` background with `#111827` cards) and color-coded severity/status badges.

## 1. Header, Lifecycle Banner & Summary Cards

![Dashboard Overview](images/dashboard-overview.png)

- **Top Navigation Bar**: displays the application title, live readiness badge (`SYSTEM HEALTHY (/ready: 200)` in green, switching to red on `503`), and action buttons (`Endpoints`, `Toggle Probe Readiness`, and `+ Report Incident`).
- **Lifecycle Banner**: summarizes the incident workflow (`Open -> Investigating -> Mitigated -> Resolved`).
- **Summary Metric Cards**: four clickable cards (`Critical SEV-1 Outages`, `Active Open Incidents`, `Resolved (24h)`, and `Total Tracked`) that filter the incident queue directly.

## 2. Incident Queue & Live Activity Stream

![Incident Queue and Live Timeline](images/incident-queue-timeline.png)

- **Active Incident Queue (Left)**: filter chips stay synced with the summary cards. Each card shows the incident ID and service, title, severity/status badges, description, assignee, and last updated timestamp. Clicking any card opens the Update Incident modal.
- **SRE Live Timeline & Activity (Right)**: chronological stream of creation events, status/severity changes, and investigation notes across incidents.

## 3. Endpoints Reference Modal

![Active Kubernetes and REST API Endpoints](images/endpoints-modal.png)

- Opens from the `Endpoints` button in the header and provides quick links to `/health`, `/ready`, `/metrics`, and `/api/incidents`.

## 4. Report New Incident Modal

![Report New Incident Modal](images/report-incident-modal.png)

- Opens from `+ Report Incident` to create an incident (`POST /api/incidents`) with title, severity (`SEV-1`–`SEV-4`), affected service, assignee, and description.
- Clicking an existing incident card opens a similar **Update Incident Status** modal (`PUT /api/incidents/{id}`) to change status/severity/assignee or append a timeline note.
