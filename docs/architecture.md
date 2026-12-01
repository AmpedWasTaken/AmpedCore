# Architecture

One core runtime; no browser, daemon or AI requirement. SML owns layout and hit-testing; the tcell host owns input and allowlisted actions. SCL validates project configuration and plugin metadata.

## Implemented code

- Bounded worker queue, cooperative cancellation, per-task deadlines, panic recovery and coalesced change notifications.
- Public compiled-in module API v1 and SCL manifest validation. Metadata is never executable.
- SQLite project configuration and terminal run history, schema versioning, parameterized SQL and serialized access.
- Native TUI with clickable views, session job status, cancellation, wheel scrolling and changed-row painting.
- Headless local doctor and single-URL HTTP header observations, persisted CLI project run summaries and JSON/HTML/Markdown reports.
- Bounded shared HTTP client with connection pooling, deadlines, header/body limits and no redirect following.

## Remaining

- Verify dependency resolution, compile, race tests and cross-platform terminal behavior.
- Pin a reviewed dependency lock; profile startup, memory and rendering. Current rendering skips unchanged rows, not SML cell-level frame differences.
- Project selection and persistence of TUI jobs; paged history, module options, dependencies and workflows.
- SMLCSS assets and theme support; keyboard focus, command palette, modals, accessible controls.
- External plugin trust, installation, capability validation and platform-specific isolation.
- Extend the HTTP service with coordinated rate limits, additional reviewed modules and explicit project target selection in the TUI.
- Structured findings, evidence redaction, deduplication and additional report formats if needed.

The module contract is not an execution sandbox. Cancellation is cooperative. Project storage must remain private; do not put credentials into project URLs, module summaries or errors.
