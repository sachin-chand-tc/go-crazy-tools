# AI-Friendly Development Guide

<!--
Copyright 2024 The go-crazy-tools Authors
Licensed under the Apache License, Version 2.0
-->

This guide describes how `go-crazy-tools` is designed to be maximally useful for AI-assisted development, code generation agents, and automated tooling workflows (including MCP/function-calling runtimes).

---

## Why AI Friendliness Matters

Modern development increasingly involves:

- AI code-generation agents writing new packages.
- Automated refactoring tools applying large-scale changes.
- MCP (Model Context Protocol) runtimes invoking registered tools.
- Semantic search over the codebase for RAG-powered assistants.
- AST-based analysis tools generating documentation or type stubs.

A codebase designed for human readability is already partially AI-friendly, but deliberate structural choices make it dramatically easier for agents to reason about, modify, and extend the code correctly.

---

## Design Decisions for AI Readability

### 1. Predictable Package Naming

Every package uses a short, single-word, lowercase name that directly describes its domain:

| Package | Domain |
|---------|--------|
| `toolkit` | Tool registration and discovery |
| `middleware` | Request/response interception |
| `plugin` | Stateful component lifecycle |
| `hooks` | Event-driven decoupling |
| `config` | Configuration retrieval |
| `log` | Structured logging |
| `errors` | Error typing and wrapping |

An AI agent can predict the import path and package contents without reading the source first.

### 2. Every Package Has a `doc.go`

Each package begins with a `doc.go` containing:
- A single-sentence summary (usable as a tool description).
- A longer description of the package's responsibilities.
- Usage examples in `// Example:` comments.

This makes packages **semantically indexable** — a vector search over `doc.go` files can quickly locate the right package for a task.

### 3. Small, Single-Method Interfaces

```go
// Tool is the minimal interface every toolkit tool must implement.
type Tool interface {
    Name() string
    Description() string
}
```

Small interfaces are easier for an LLM to satisfy when generating an implementation. They also have clear, verifiable contracts.

### 4. Consistent Constructor Pattern

Every public type is constructed via `NewXxx(opts ...Option)`:

```go
reg  := toolkit.NewRegistry()
mgr  := plugin.NewManager(plugin.WithLogger(l))
bus  := hooks.NewBus()
chain := middleware.NewChain(mw1, mw2)
```

An agent knows exactly what constructor to call without reading implementation details.

### 5. Functional Options for Extensibility

All `Option` types follow the same shape:

```go
type Option func(*xxxOptions)

func WithFoo(v FooType) Option { return func(o *xxxOptions) { o.foo = v } }
```

An agent generating a new option only needs to follow this pattern — no framework magic to understand.

### 6. Structured Godoc Comments

Every exported symbol has:
- A first sentence usable as a one-line description (used by `godoc`, `pkgsite`, and AI summaries).
- Parameter descriptions where non-obvious.
- `// Example:` blocks for non-trivial usage.

### 7. Zero Global State

No `init()` functions, no package-level singletons. Everything is constructed and injected explicitly. This makes it safe for an agent to generate code that uses multiple instances in the same process without hidden interactions.

### 8. Error Kinds as Semantic Tags

```go
// KindNotFound indicates a requested resource does not exist.
const KindNotFound = Kind("not_found")
```

Machine-readable error kinds allow agents and runtime systems to programmatically branch on error semantics without parsing error strings.

---

## MCP / Function-Calling Integration

The `pkg/toolkit` Registry is designed to be the bridge between `go-crazy-tools` and MCP/function-calling runtimes:

```go
// Generate a function-calling manifest from the registry.
reg := toolkit.NewRegistry()
reg.Register(myTool)

manifest := make([]map[string]any, 0, len(reg.All()))
for _, t := range reg.All() {
    manifest = append(manifest, map[string]any{
        "name":        t.Name(),
        "description": t.Description(),
    })
}
// Pass manifest to your MCP server or OpenAI function schema builder.
```

Future versions will add an optional `Schema() json.RawMessage` method to `Tool` for full JSON Schema function definitions.

---

## AST-Friendly Patterns

- **No `reflect` in hot paths** — all type dispatching is done via interfaces, making static analysis straightforward.
- **No unexported embedded types in public structs** — AST tools can enumerate all public fields.
- **Consistent file layout per package**: `doc.go → <name>.go → <name>_test.go`.
- **No build constraints** on non-platform-specific files — all files compile on all platforms.

---

## Code Generation Friendliness

### `go generate` Hooks

Files that require generation include a `//go:generate` directive explaining exactly what to run. Generated files are always suffixed `_generated.go` and include a `// Code generated ... DO NOT EDIT.` header.

### Interface Mocking

All interfaces are kept small enough to be easily mocked with `go generate` + `moq` or `mockgen`:

```bash
# Example: generate a mock for log.Logger
go generate ./pkg/log/
```

### Stable Import Paths

The module root is `github.com/sachin-chand-tc/go-crazy-tools`. All public packages are rooted at `.../pkg/<name>`. This never changes within a major version, making it safe for code generators to hard-code import paths.

---

## Semantic Discoverability Checklist

When adding a new package, ensure:

- [ ] `doc.go` contains a one-sentence summary as the first godoc line.
- [ ] All exported types have their purpose in the first godoc sentence.
- [ ] The core interface is named after the package concept (e.g., `Logger` in `log`, `Plugin` in `plugin`).
- [ ] At least one `Example_` function exists in `_test.go` for godoc playground rendering.
- [ ] The package is listed in `README.md` package table.
- [ ] The package is listed in `docs/architecture.md`.

---

## Future Directions

| Feature | Description |
|---------|-------------|
| JSON Schema on `Tool` | Emit full OpenAPI/JSON Schema for AI function calling |
| Semantic versioning manifest | Machine-readable `versions.json` for agent dependency planning |
| `pkg/agent` | First-class agent task runner that chains toolkit tools |
| OpenTelemetry hooks | Structured trace/span events on all plugin and middleware calls |
| Auto-generated index | `docs/INDEX.md` generated from godoc summaries via `go doc` |
