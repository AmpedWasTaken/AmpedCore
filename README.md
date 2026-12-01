# AmpedCore

A modular security assessment framework for Go, powered by SML and SCL.

Early development: native interactive TUI, local module registry and SCL project validation.

```sh
go mod tidy
go run ./cmd/amped modules
go run ./cmd/amped tui
go run ./cmd/amped project check examples/project.scl
```

See [architecture](docs/architecture.md). Only assess systems you own or have explicit permission to test.
