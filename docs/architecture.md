# Architecture Overview

<!--
Copyright 2024 The go-crazy-tools Authors
Licensed under the Apache License, Version 2.0
-->

This document describes the high-level architecture of `go-crazy-tools`, the design decisions behind it, and the trade-offs of alternative directions.

---

## Design Philosophy

> Build a **modular toolkit ecosystem** — not a monolithic framework.

The repository is intentionally structured so that each package:

1. Can be imported independently with zero coupling to other packages.
2. Exposes its behaviour through narrow, stable interfaces.
3. Delegates cross-cutting concerns (logging, configuration, observability) through adapter injection rather than hard dependencies.
4. Is testable in isolation without mocking an entire framework.

### Core Principles

| Principle | Implementation |
|-----------|---------------|
| **Composition over inheritance** | Small interfaces, functional combinators, middleware chains |
| **Explicit over implicit** | No `init()` globals; pass dependencies as constructor arguments |
| **Zero-magic** | No reflection-heavy code generation at runtime; prefer type-safe generics |
| **Dependency direction** | `internal/ → (nothing)`, `pkg/ → internal/`, `examples/ → pkg/` |
| **API stability** | Semantic versioning; breaking changes only on major bumps |

---

## Repository Layout

```
go-crazy-tools/
├── go.mod                     # single module root
├── LICENSE / NOTICE           # Apache 2.0 legal files
├── README.md / CONTRIBUTING.md / CHANGELOG.md
├── Makefile                   # developer shortcuts
├── .golangci.yml              # lint configuration
│
├── internal/                  # private implementation helpers
│   ├── version/               # compile-time version constants
│   └── registry/              # generic key/value registry (no external deps)
│
├── pkg/                       # stable, importable public packages
│   ├── toolkit/               # core Tool interface + Registry
│   ├── middleware/            # composable Handler/Middleware/Chain
│   ├── plugin/                # Plugin interface + lifecycle Manager
│   ├── hooks/                 # synchronous/async event Bus
│   ├── config/                # Provider interface + Map implementation
│   ├── log/                   # Logger interface + Noop/Std adapters
│   └── errors/                # Kind-typed errors + sentinel helpers
│
├── examples/                  # runnable demonstration programs
│   ├── basic/
│   ├── middleware/
│   └── plugin/
│
└── docs/                      # architecture and contributor guides
    ├── architecture.md        # ← this file
    ├── extensibility.md
    └── ai-friendly.md
```

### Dependency Direction (strict acyclic)

```
examples → pkg → internal
                      ↑
             no pkg imports internal cross-package
```

`internal/registry` is the only shared mutable foundation; all `pkg/` packages wrap it with domain-specific types.

---

## Package Purposes

### `pkg/toolkit`

The conceptual centre of the framework. Defines the `Tool` interface that every tool must satisfy and the `Registry` type for discovery and retrieval.

```go
// Tool is the minimal interface every toolkit tool must implement.
type Tool interface {
    Name() string        // unique, dot-separated identifier e.g. "cache.redis"
    Description() string // human and machine-readable one-liner
}
```

### `pkg/middleware`

Implements a generic, type-safe middleware chain pattern inspired by HTTP middleware but applicable to any `Request → Response` flow.

```
Handler[Req, Resp] ← wrapped by → Middleware[Req, Resp] ← composed by → Chain
```

### `pkg/plugin`

Defines a lifecycle-aware `Plugin` interface (`Init`, `Start`, `Stop`) and a `Manager` that calls these hooks in dependency order.

### `pkg/hooks`

An in-process event bus for lifecycle events. Hooks can be synchronous (blocking) or asynchronous (goroutine-per-subscriber). Designed as an internal decoupling mechanism.

### `pkg/config`

A provider-pattern abstraction over configuration sources. Ships with a `Map` implementation backed by an `any` map; teams wire in Viper, environment variables, or Vault adapters without changing call sites.

### `pkg/log`

A minimal `Logger` interface (structured key/value pairs). Ships with `NoopLogger` and `StdLogger`. Designed so that `slog`, `zap`, or `logrus` adapters can be dropped in.

### `pkg/errors`

Opinionated error wrapping with a `Kind` taxonomy (e.g., `KindNotFound`, `KindUnauthorized`, `KindInternal`). Fully compatible with `errors.Is` / `errors.As`.

---

## Architectural Directions Considered

### 1. Standard Library Style Toolkit ✅ (chosen direction)

**Tradeoffs:** Stable, idiomatic, low magic.  
**Scalability:** Each package scales independently; no shared global state.  
**DX:** Familiar to any Go developer. Minimal learning curve.  
**API Stability:** Very high — interfaces change infrequently.  
**Extensibility:** Through interfaces and adapters.  
**Maintenance:** Low complexity — no framework machinery to maintain.  
**Open-Source Suitability:** Excellent — follows the pattern of `encoding/json`, `net/http`.

### 2. Middleware-Oriented Ecosystem

**Tradeoffs:** Great for HTTP/RPC flows; less natural for non-request/response tools.  
**Chosen for:** `pkg/middleware` as a sub-pattern, not the entire framework.

### 3. Functional Composable Utilities

**Tradeoffs:** Elegant API; heavy use of generics can complicate tooling.  
**Adopted partially** in `pkg/middleware` combinators.

### 4. Plugin-Based Architecture

**Tradeoffs:** Maximum extensibility; adds complexity (lifecycle management, dependency ordering).  
**Chosen for:** `pkg/plugin` as an opt-in module.

### 5. Agent/Tool Runtime Ecosystem

**Tradeoffs:** Powerful for AI agents; immature Go ecosystem.  
**Future direction:** `pkg/toolkit` registry is designed to be consumed by MCP/tool-calling runtimes.

### 6. Distributed Systems Primitives Toolkit

**Tradeoffs:** High value; requires external dependencies (gRPC, etcd).  
**Future direction:** Separate `pkg/distributed` once core is stable.

### 7. AI-Native Backend Utilities

**Tradeoffs:** Cutting edge; rapidly evolving.  
**Future direction:** `pkg/ai` module, guided by `docs/ai-friendly.md`.

### 8. Event-Driven Infrastructure Toolkit

**Tradeoffs:** Broad applicability; risks scope creep.  
**Partially adopted** via `pkg/hooks` (in-process events).

---

## Versioning Strategy

- **Pre-v1**: Anything in `v0.x.y` may change without notice. Use with a pinned version.
- **v1+**: Full semantic versioning guarantees. Breaking changes require a major bump and a migration guide in `CHANGELOG.md`.
- Import path stability: major version changes use the `/v2` suffix convention.

---

## Monorepo vs Multi-Module

Currently a **single-module monorepo**. This keeps `go get` simple and ensures atomic cross-package changes.

When a package reaches independent stability (e.g., `pkg/distributed`), it may graduate to its own module at `go.mod` level while remaining in this repository.

---

## Backward Compatibility Guidelines

1. **Never remove or rename exported identifiers** in a patch or minor release.
2. **Never change a method signature** without a deprecation notice in the previous minor release.
3. Add new methods via **optional interface embedding** (check with `interface { NewMethod() }` type assertion) rather than directly on existing interfaces.
4. Use the **Functional Options** pattern to extend constructor APIs without breaking existing callers.
