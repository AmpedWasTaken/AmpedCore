# AmpedCore

A modular terminal security assessment framework powered by Go, SML and SCL.

Early development build. Includes a native clickable workspace, a bounded asynchronous job runtime, a compiled-in plugin API, SCL project and manifest validation, and local SQLite project/run history.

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
