# Dashboard UI Overview

The web interface is served on `/` (default port `8080`) and styled in `web/static/css/style.css` using a dark slate theme (`#090d16` background with `#111827` cards) and color-coded severity/status badges.

## Layout Breakdown

### 1. Top Navigation Bar
- **Brand block** on the left showing `DevOps Incident Board` (`v1.0.0`).
- **Probe status badge** showing `SYSTEM HEALTHY (/ready: 200)` in green when ready, switching to red `(/ready: 503)` when toggled.
- **Action buttons** on the right:
  - `Endpoints`: opens a modal listing `/health`, `/ready`, `/metrics`, and `/api/incidents` with direct links.
  - `Toggle Probe Readiness`: calls `/api/toggle-readiness` so you can test Kubernetes readiness probe failures live.
  - `+ Report Incident`: opens the incident creation modal.

### 2. Lifecycle Banner & Summary Metric Cards
- A short workflow banner explains the incident lifecycle (`Open -> Investigating -> Mitigated -> Resolved`).
- Four clickable metric cards sit across the top of the workspace:
  - **Critical SEV-1 Outages** (filters to `SEV-1` when clicked)
  - **Active Open Incidents** (filters to active non-resolved incidents)
  - **Resolved (24h)** (filters to resolved incidents)
  - **Total Tracked** (resets filter to all incidents)

### 3. Main Two-Column Workspace
- **Left Panel — Active Incident Queue**:
  - Filter chips (`All Incidents`, `SEV-1 Critical`, `Open / Active`, `Investigating`, `Resolved`) stay synced with the metric cards.
  - Each incident card displays its ID and affected service (for example `INC-809123 • payment-gateway`), title, severity and status badges, description, assignee, and last updated timestamp.
  - Clicking any incident card opens the **Update Incident Status** modal pre-filled with that incident's current values.
- **Right Panel — SRE Live Timeline & Activity**:
  - Displays a chronological feed of timeline events across incidents (`created`, `status_change`, `severity_change`, and manual investigation notes) with author and timestamp.

### 4. Interactive Modals
- **Report New Incident**: captures Title, Severity (`SEV-1`–`SEV-4`), Affected Microservice, On-Call Assignee, and Description, then submits `POST /api/incidents`.
- **Update Incident Status**: allows changing Status, Severity, Assignee, and adding a Timeline Update Note via `PUT /api/incidents/{id}`.
- **Endpoints Modal**: quick-reference links to test `/health`, `/ready`, `/metrics`, and `/api/incidents` directly in new tabs.

