# Extensibility Guide

<!--
Copyright 2024 The go-crazy-tools Authors
Licensed under the Apache License, Version 2.0
-->

This document explains the extensibility patterns baked into `go-crazy-tools` and how to use them to adapt, extend, or replace any part of the toolkit without forking the repository.

---

## Overview of Extension Points

| Pattern | Package | Use Case |
|---------|---------|----------|
| Interface adapters | All `pkg/` | Swap implementations (logger, config, etc.) |
| Middleware chain | `pkg/middleware` | Intercept and transform request/response flows |
| Plugin lifecycle | `pkg/plugin` | Register stateful components with Init/Start/Stop |
| Event hooks | `pkg/hooks` | Decouple producers and consumers of lifecycle events |
| Functional options | All constructors | Extend constructor APIs without breaking callers |
| Tool registration | `pkg/toolkit` | Discover and invoke named tools at runtime |

---

## 1. Interface Adapters

The adapter pattern allows you to plug in any third-party library by wrapping it in the interface the toolkit expects.

### Logger Adapter Example (zap)

```go
// Copyright 2024 The go-crazy-tools Authors
// Licensed under the Apache License, Version 2.0

package zaplog

import (
    "go.uber.org/zap"
    "github.com/sachin-chand-tc/go-crazy-tools/pkg/log"
)

// ZapAdapter wraps a *zap.SugaredLogger to satisfy log.Logger.
type ZapAdapter struct{ s *zap.SugaredLogger }

// New returns a ZapAdapter that satisfies log.Logger.
func New(s *zap.SugaredLogger) log.Logger { return &ZapAdapter{s: s} }

func (a *ZapAdapter) Info(msg string, args ...any)  { a.s.Infow(msg, args...) }
func (a *ZapAdapter) Warn(msg string, args ...any)  { a.s.Warnw(msg, args...) }
func (a *ZapAdapter) Error(msg string, args ...any) { a.s.Errorw(msg, args...) }
func (a *ZapAdapter) Debug(msg string, args ...any) { a.s.Debugw(msg, args...) }
```

### Config Adapter Example (Viper)

```go
// ViperProvider wraps viper.Viper to satisfy config.Provider.
type ViperProvider struct{ v *viper.Viper }

func (p *ViperProvider) Get(key string) (any, bool) {
    if !p.v.IsSet(key) { return nil, false }
    return p.v.Get(key), true
}
func (p *ViperProvider) Set(key string, val any) { p.v.Set(key, val) }
```

---

## 2. Middleware Chain

The `pkg/middleware` chain implements the classic **handler wrapping** pattern generalised with Go generics so it works for any `Request`/`Response` pair — not just HTTP.

### Defining a Custom Middleware

```go
// TracingMiddleware adds a trace ID to every request context.
func TracingMiddleware[Req, Resp any](next middleware.Handler[Req, Resp]) middleware.Handler[Req, Resp] {
    return middleware.HandlerFunc[Req, Resp](func(ctx context.Context, req Req) (Resp, error) {
        ctx = context.WithValue(ctx, traceKey{}, uuid.New().String())
        return next.Handle(ctx, req)
    })
}
```

### Composing a Chain

```go
chain := middleware.NewChain(
    TracingMiddleware[MyReq, MyResp],
    LoggingMiddleware[MyReq, MyResp],
    AuthMiddleware[MyReq, MyResp],
)
handler := chain.Then(myBusinessHandler)
resp, err := handler.Handle(ctx, req)
```

Middleware is applied in declaration order (outermost first), matching the mental model of HTTP middleware stacks.

---

## 3. Plugin Lifecycle

Plugins are stateful components with a well-defined lifecycle: `Init → Start → (running) → Stop`.

### Implementing a Plugin

```go
// CachePlugin is a Redis-backed caching plugin.
type CachePlugin struct {
    client *redis.Client
    cfg    config.Provider
}

func (p *CachePlugin) Name() string        { return "cache.redis" }
func (p *CachePlugin) Description() string { return "Redis-backed cache plugin." }

func (p *CachePlugin) Init(ctx context.Context) error {
    addr, _ := p.cfg.Get("redis.addr")
    p.client = redis.NewClient(&redis.Options{Addr: addr.(string)})
    return p.client.Ping(ctx).Err()
}

func (p *CachePlugin) Start(ctx context.Context) error { return nil }

func (p *CachePlugin) Stop(ctx context.Context) error {
    return p.client.Close()
}
```

### Registering and Running Plugins

```go
mgr := plugin.NewManager(plugin.WithLogger(logger))
mgr.Register(&CachePlugin{cfg: cfg})
mgr.Register(&MetricsPlugin{})

if err := mgr.InitAll(ctx); err != nil { log.Fatal(err) }
if err := mgr.StartAll(ctx); err != nil { log.Fatal(err) }

// On shutdown:
if err := mgr.StopAll(ctx); err != nil { log.Fatal(err) }
```

---

## 4. Event Hooks

`pkg/hooks` provides an in-process event bus for lifecycle events. This lets you decouple components that need to react to events without creating direct import cycles.

### Publishing and Subscribing

```go
bus := hooks.NewBus()

// Subscribe (returns an unsubscribe function).
unsub := bus.Subscribe("plugin.started", func(ctx context.Context, e hooks.Event) error {
    fmt.Printf("plugin started: %v\n", e.Payload)
    return nil
})
defer unsub()

// Publish.
bus.Publish(ctx, hooks.Event{Topic: "plugin.started", Payload: map[string]any{"name": "cache.redis"}})
```

### Async Hooks

```go
bus.SubscribeAsync("metrics.recorded", func(ctx context.Context, e hooks.Event) error {
    // Runs in its own goroutine; errors are sent to the bus error handler.
    return recordToPrometheus(e.Payload)
})
```

---

## 5. Functional Options

All constructors in `go-crazy-tools` accept variadic `Option` functions, allowing future fields to be added without breaking existing callers.

### Pattern

```go
type managerOptions struct {
    logger    log.Logger
    maxPlugins int
}

// Option configures a Manager.
type Option func(*managerOptions)

// WithLogger sets the logger used by the Manager.
func WithLogger(l log.Logger) Option {
    return func(o *managerOptions) { o.logger = l }
}

// WithMaxPlugins limits the number of registered plugins.
func WithMaxPlugins(n int) Option {
    return func(o *managerOptions) { o.maxPlugins = n }
}
```

---

## 6. Tool Registration

The `pkg/toolkit` Registry enables runtime discovery of tools — essential for AI agent / MCP integrations.

```go
reg := toolkit.NewRegistry()
reg.Register(myTool)

// Discover all tools (for AI function-calling manifest generation).
for _, t := range reg.All() {
    fmt.Printf("tool: %s — %s\n", t.Name(), t.Description())
}

// Retrieve by name.
t, ok := reg.Get("cache.redis")
```

---

## Adding a New Extension Package

1. Create `pkg/<name>/` with:
   - `doc.go` — package comment
   - `<name>.go` — public API
   - `<name>_test.go` — unit tests
2. Define the core interface in `<name>.go`.
3. Provide at least one concrete implementation.
4. Wire the package in `examples/` to validate the developer experience.
5. Update `CHANGELOG.md` under `[Unreleased]`.
6. Open a PR.
