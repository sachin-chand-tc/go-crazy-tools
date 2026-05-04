# Changelog

<!--
Copyright 2024 The go-crazy-tools Authors
Licensed under the Apache License, Version 2.0

All notable changes to this project will be documented in this file.
The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
-->

## [Unreleased]

### Added
- Initial project scaffolding: module, package structure, CI/CD, docs
- `pkg/toolkit` – core `Tool` interface and `Registry` for tool registration
- `pkg/middleware` – composable `Chain` and typed `Handler`/`Middleware` types
- `pkg/plugin` – `Plugin` interface, `Manager` for lifecycle management
- `pkg/hooks` – `Bus` for synchronous/asynchronous lifecycle event hooks
- `pkg/config` – `Provider` interface with `Map`-backed in-memory implementation
- `pkg/log` – `Logger` interface and `NoopLogger` / `StdLogger` adapters
- `pkg/errors` – sentinel errors, `Kind`-typed error wrapping, and `Is`/`As` helpers
- `internal/version` – compile-time version constants
- `internal/registry` – shared generic key/value registry used by public packages
- `examples/basic` – minimal toolkit wiring example
- `examples/middleware` – middleware chain composition example
- `examples/plugin` – plugin registration and lifecycle example
- `docs/architecture.md` – architectural overview and design decisions
- `docs/extensibility.md` – extensibility patterns (middleware, plugin, hooks, adapters)
- `docs/ai-friendly.md` – AI/agentic development guide for this codebase
- `.github/workflows/ci.yml` – continuous integration workflow
- `.github/workflows/release.yml` – automated release workflow
- GitHub issue and PR templates
- `Makefile` with standard targets (build, test, lint, fmt, tidy, ci)
- `.golangci.yml` linting configuration

[Unreleased]: https://github.com/sachin-chand-tc/go-crazy-tools/compare/HEAD...HEAD
