# go-crazy-tools

[![CI](https://github.com/sachin-chand-tc/go-crazy-tools/actions/workflows/ci.yml/badge.svg)](https://github.com/sachin-chand-tc/go-crazy-tools/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/sachin-chand-tc/go-crazy-tools.svg)](https://pkg.go.dev/github.com/sachin-chand-tc/go-crazy-tools)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)
[![Go 1.22+](https://img.shields.io/badge/go-1.22+-00ADD8.svg)](https://go.dev/dl/)

> **Opinionated, extensible, and composable Go tools you can drop directly into production backends.**

`go-crazy-tools` is a **modular toolkit ecosystem** — not a monolithic framework. Every package can be imported independently, wired together through clean interfaces, and extended without modifying the library itself.

---

## Design Goals

| Goal | How |
|------|-----|
| High-performance backends | Zero allocations in hot paths; generics over reflection |
| Distributed-systems friendly | Context-first APIs; explicit cancellation; no hidden globals |
| Cloud-native compatible | Structured logging; OpenTelemetry-ready hooks |
| Long-term maintainability | Semantic versioning; backward-compatibility guidelines |
| AI/agent friendly | Predictable naming; small interfaces; runtime tool registry |

---

## Packages

| Package | Import Path | Description |
|---------|------------|-------------|
| `toolkit` | `.../pkg/toolkit` | Core `Tool` interface and `Registry` for runtime discovery |
| `middleware` | `.../pkg/middleware` | Generic, type-safe middleware `Chain` for any Req/Resp flow |
| `plugin` | `.../pkg/plugin` | `Plugin` interface and `Manager` with Init/Start/Stop lifecycle |
| `hooks` | `.../pkg/hooks` | In-process sync/async event `Bus` for lifecycle decoupling |
| `config` | `.../pkg/config` | `Provider` interface with `Map`-backed in-memory implementation |
| `log` | `.../pkg/log` | Minimal `Logger` interface with Noop and slog adapters |
| `errors` | `.../pkg/errors` | `Kind`-typed errors; `errors.Is`/`As`-compatible wrapping |

---

## Quick Start

```bash
go get github.com/sachin-chand-tc/go-crazy-tools
```

### Register a Tool

```go
import "github.com/sachin-chand-tc/go-crazy-tools/pkg/toolkit"

type MyTool struct{}
func (MyTool) Name() string        { return "example.my-tool" }
func (MyTool) Description() string { return "Does something useful." }

reg := toolkit.NewRegistry()
_ = reg.Register(MyTool{})

t, ok := reg.Get("example.my-tool")
fmt.Println(t.Description()) // "Does something useful."
```

### Build a Middleware Chain

```go
import "github.com/sachin-chand-tc/go-crazy-tools/pkg/middleware"

chain := middleware.NewChain(loggingMiddleware, authMiddleware)
handler := chain.Then(myBusinessHandler)
resp, err := handler.Handle(ctx, req)
```

### Manage Plugin Lifecycles

```go
import "github.com/sachin-chand-tc/go-crazy-tools/pkg/plugin"

mgr := plugin.NewManager(plugin.WithLogger(logger))
_ = mgr.Register(dbPlugin)
_ = mgr.Register(cachePlugin)

_ = mgr.InitAll(ctx)
_ = mgr.StartAll(ctx)
defer mgr.StopAll(ctx)
```

### Publish and Subscribe to Events

```go
import "github.com/sachin-chand-tc/go-crazy-tools/pkg/hooks"

bus := hooks.NewBus()
unsub := bus.Subscribe("app.ready", func(ctx context.Context, e hooks.Event) error {
    fmt.Println("app is ready!", e.Payload)
    return nil
})
defer unsub()

_ = bus.Publish(ctx, hooks.Event{Topic: "app.ready", Payload: "v1"})
```

### Structured Errors with Kind

```go
import "github.com/sachin-chand-tc/go-crazy-tools/pkg/errors"

err := errors.New(errors.KindNotFound, "user not found")
if errors.IsKind(err, errors.KindNotFound) {
    // respond with 404
}
```

---

## Examples

Runnable examples live in [`examples/`](examples/):

```bash
go run ./examples/basic/       # tool registry
go run ./examples/middleware/  # middleware chain
go run ./examples/plugin/      # plugin lifecycle
```

---

## Repository Layout

```
go-crazy-tools/
├── pkg/           # stable, importable public packages
│   ├── toolkit/
│   ├── middleware/
│   ├── plugin/
│   ├── hooks/
│   ├── config/
│   ├── log/
│   └── errors/
├── internal/      # private implementation helpers
│   ├── registry/
│   └── version/
├── examples/      # runnable usage demonstrations
└── docs/          # architecture, extensibility, and AI-friendly guides
```

See [`docs/architecture.md`](docs/architecture.md) for the full design rationale.

---

## Development

```bash
make build         # compile all packages
make test          # run tests with race detector
make lint          # run golangci-lint
make ci            # full local pipeline (tidy + vet + lint + test)
make test-cover    # generate HTML coverage report
```

Requires Go 1.22+ and [golangci-lint](https://golangci-lint.run/usage/install/).

---

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md). All contributions must:
- pass `make ci`
- include tests
- follow the Apache 2.0 license header requirement

---

## Versioning

This project follows [Semantic Versioning](https://semver.org/).
The current pre-v1 series (`v0.x.y`) may have API changes between minor releases.
See [CHANGELOG.md](CHANGELOG.md) for the history.

---

## License

Copyright 2024 The go-crazy-tools Authors.
Licensed under the [Apache License, Version 2.0](LICENSE).
