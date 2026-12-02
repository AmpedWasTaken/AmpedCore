# Architecture

One core runtime; no browser, daemon or AI requirement. SML owns layout and hit-testing; the tcell host owns input and allowlisted actions. SCL validates project configuration and plugin metadata.

## Implemented code

- Bounded worker queue, cooperative cancellation, per-task deadlines, panic recovery and coalesced change notifications.
- Public compiled-in module API v1 and SCL manifest validation. Metadata is never executable. SQLite plugin catalog supports explicit registration, version replacement and removal.
- SQLite project configuration and terminal run history, schema versioning, parameterized SQL and serialized access.
- Native TUI with clickable views, project selection, persisted local runs, cached history, session job status, cancellation, wheel scrolling and changed-row painting. CLI and TUI local module execution share workspace service.
- Headless local doctor and single-URL HTTP header observations, persisted CLI project run summaries and JSON/HTML/Markdown reports.
- Bounded shared HTTP client with connection pooling, deadlines, header/body limits and no redirect following.

## Remaining

- Verify dependency resolution, compile, race tests and cross-platform terminal behavior.
- Pin a reviewed dependency lock; profile startup, memory and rendering. Current rendering skips unchanged rows, not SML cell-level frame differences.
- Project selection and persisted local TUI runs are implemented; history is capped at 20 recent runs. Remaining: pagination, module options, dependencies and workflows.
- Optional SMLCSS layout assets and basic keyboard selection are implemented. Remaining: full color/state theme integration, keyboard focus, modals and accessible controls.
- External plugin package installation, trust, capability validation and platform-specific isolation. Metadata registration is implemented.
- Extend the HTTP service with coordinated rate limits, additional reviewed modules and explicit project target selection in the TUI.
- Structured findings, evidence redaction, deduplication and additional report formats if needed.

The module contract is not an execution sandbox. Cancellation is cooperative. Project storage must remain private; do not put credentials into project URLs, module summaries or errors.

The command palette uses a fixed action catalog and session-only bounded history. It never interprets shell commands. Module filtering is local and case-insensitive.
