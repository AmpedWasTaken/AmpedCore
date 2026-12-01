# AmpedCore

A modular security assessment framework for Go, powered by SML and SCL.

AmpedCore separates the terminal UI, project configuration and module runtime. The initial development version focuses on the foundation, not exploit automation.

```sh
go mod tidy
go run ./cmd/amped modules
go run ./cmd/amped tui
go run ./cmd/amped project check examples/project.scl
```

See [architecture](docs/architecture.md) for the planned boundaries and development milestones. Only assess systems you own or have explicit permission to test.
