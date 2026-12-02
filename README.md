# AmpedCore

A modular terminal security assessment framework powered by Go, SML and SCL.

Early development build. Includes a native clickable workspace with project selection and saved history, a bounded asynchronous job runtime, a compiled-in plugin API, SCL project and manifest validation, and local SQLite project/run history.

```sh
go mod tidy
go run ./cmd/amped tui
go run ./cmd/amped project add examples/project.scl
go run ./cmd/amped projects
go run ./cmd/amped modules
go run ./cmd/amped run core/doctor --project local-lab
go run ./cmd/amped results local-lab
go run ./cmd/amped run http/headers --project local-lab --authorized
go run ./cmd/amped report local-lab --format html > report.html
go run ./cmd/amped plugin check examples/plugins/doctor/plugin.scl
```

[Architecture](docs/architecture.md) · [Plugin SDK](docs/plugin-sdk.md)

The doctor module is local-only. The HTTP header module performs one read-only request against the configured target, without redirects or raw response retention. It reports observations, not verified vulnerabilities. Third-party executable plugins are not included yet. Only assess systems you own or have explicit permission to test.

## Terminal workspace

Select a project in Projects, then use Modules to launch a local module. Jobs shows session status; History displays saved runs. Use Tab / Shift+Tab to select and Enter to apply. HTTP observations currently remain CLI-only.

For custom layout assets, point `AMPEDCORE_UI_ASSETS` at an SML asset directory (see `examples/theme`). The host accepts only its known action IDs; SMLCSS controls layout styling while terminal colors remain host-owned.

## Plugin catalog and commands

Use `amped plugin install <plugin.scl>`, `amped plugins`, `amped plugin show <id>`, `amped plugin update <plugin.scl>` and `amped plugin remove <id>` to manage validated metadata. Registration does not copy or execute plugin code. Updates are explicit version replacements, not automatic downloads or upgrade-only enforcement.

The TUI command palette opens with Ctrl+P or Commands. Type to filter, Tab to select, Enter to apply and Ctrl+R to revisit commands from this session. In Modules, type to filter the module list; Escape returns to the dashboard.
