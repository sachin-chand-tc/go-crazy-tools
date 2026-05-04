# Contributing to go-crazy-tools

<!--
Copyright 2024 The go-crazy-tools Authors
Licensed under the Apache License, Version 2.0
-->

Thank you for your interest in contributing! This document is your starting point for everything contribution-related.

---

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Workflow](#development-workflow)
- [Commit Message Convention](#commit-message-convention)
- [Pull Request Guidelines](#pull-request-guidelines)
- [Coding Standards](#coding-standards)
- [Testing Requirements](#testing-requirements)
- [Documentation](#documentation)
- [Release Process](#release-process)
- [License](#license)

---

## Code of Conduct

All participants are expected to uphold the [Contributor Covenant Code of Conduct](https://www.contributor-covenant.org/version/2/1/code_of_conduct/). Be respectful, inclusive, and constructive.

---

## Getting Started

### Prerequisites

| Tool | Minimum Version | Install |
|------|-----------------|---------|
| Go   | 1.22            | https://go.dev/dl/ |
| Make | any             | system package manager |
| golangci-lint | v1.57+ | `go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest` |

### Fork and Clone

```bash
# Fork via the GitHub UI, then:
git clone https://github.com/<YOUR_USER>/go-crazy-tools.git
cd go-crazy-tools
git remote add upstream https://github.com/sachin-chand-tc/go-crazy-tools.git
```

### Build and Test

```bash
make build    # compiles all packages
make test     # runs tests with race detector
make lint     # runs golangci-lint
make ci       # full local CI pipeline (tidy + vet + lint + test)
```

---

## Development Workflow

1. **Sync your fork** before starting work:
   ```bash
   git fetch upstream
   git rebase upstream/main
   ```

2. **Create a feature branch** named descriptively:
   ```bash
   git checkout -b feat/plugin-lifecycle-hooks
   ```

3. **Make changes** following the [Coding Standards](#coding-standards).

4. **Write or update tests** (see [Testing Requirements](#testing-requirements)).

5. **Run the full CI pipeline** locally:
   ```bash
   make ci
   ```

6. **Commit** using the [Conventional Commits](#commit-message-convention) format.

7. **Push and open a PR** targeting `main`.

---

## Commit Message Convention

We follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):

```
<type>(<scope>): <short summary>

[optional body]

[optional footer(s)]
```

### Types

| Type | When to use |
|------|-------------|
| `feat` | New feature |
| `fix` | Bug fix |
| `docs` | Documentation only |
| `style` | Formatting, no logic change |
| `refactor` | Code restructuring without feature/fix |
| `perf` | Performance improvement |
| `test` | Adding or correcting tests |
| `chore` | Build system, tooling, dependencies |
| `ci` | CI/CD configuration |
| `revert` | Revert a previous commit |

### Examples

```
feat(plugin): add lifecycle hook support for plugin registration
fix(errors): correct sentinel error comparison in Unwrap chain
docs(readme): update quick-start example for v0.3
```

---

## Pull Request Guidelines

- Keep PRs focused — one logical change per PR.
- Reference the related issue: `Closes #42`.
- Fill in the pull request template completely.
- Ensure all CI checks pass before requesting review.
- Squash trivial fixup commits before merge (or use `--fixup` + autosquash).
- Breaking changes **must** include a `BREAKING CHANGE:` footer and update `CHANGELOG.md`.

---

## Coding Standards

### General

- Follow [Effective Go](https://go.dev/doc/effective_go) and the [Google Go Style Guide](https://google.github.io/styleguide/go/).
- All exported symbols **must** have a complete, sentence-terminated godoc comment.
- Use `context.Context` as the first parameter for any function that may block or perform I/O.
- Prefer interfaces over concrete types in public APIs.
- Avoid `init()` functions — use explicit initialization instead.
- Do not use global mutable state; pass dependencies explicitly.

### Package Naming

- Short, lowercase, single-word names (e.g., `toolkit`, `plugin`, `hooks`).
- No underscores, no `util` or `common` catch-all packages.
- Each package should have a single, clear purpose documented in its `doc.go`.

### Error Handling

- Always wrap errors with context using `fmt.Errorf("operation: %w", err)`.
- Use the `errors` package in `pkg/errors/` for sentinel errors and structured error types.
- Never silently discard errors.

### Interfaces

- Define interfaces at the consumer side (where they are used), not the producer side.
- Keep interfaces small — prefer single-method interfaces where possible.
- Document the contract (pre/post-conditions) in the interface godoc.

### Dependency Management

- Use the minimum set of dependencies required.
- Every new external dependency requires a justification comment in the PR.
- Pin exact versions in `go.mod`; run `make tidy` to keep it clean.

---

## Testing Requirements

- All new code **must** have corresponding tests.
- Target ≥ 80% statement coverage for new packages.
- Use `testify/assert` only if it already exists in the package — prefer stdlib `testing` otherwise.
- Table-driven tests are strongly preferred:
  ```go
  tests := []struct {
      name string
      // ...
  }{
      {name: "happy path", ...},
      {name: "error case", ...},
  }
  for _, tt := range tests {
      t.Run(tt.name, func(t *testing.T) {
          // ...
      })
  }
  ```
- Use `-race` flag (enforced by `make test`).
- Add `t.Parallel()` to every test that does not mutate shared state.
- Integration tests go in a `_test` package and should be guarded by `//go:build integration`.

---

## Documentation

- Every public package must have a `doc.go` with a package-level comment.
- Complex algorithms or non-obvious design decisions should have inline comments.
- Keep `docs/` up to date with architectural changes.
- Examples in `examples/` should compile and run successfully (`go run ./examples/<name>/`).

---

## Release Process

Releases follow [Semantic Versioning](https://semver.org/):

| Increment | When |
|-----------|------|
| `PATCH`   | Backward-compatible bug fixes |
| `MINOR`   | New backward-compatible features |
| `MAJOR`   | Breaking API changes |

Steps:
1. Update `CHANGELOG.md` under `[Unreleased]`.
2. Bump the version in `internal/version/version.go`.
3. Open a PR titled `release: vX.Y.Z`.
4. After merge, create and push a git tag: `git tag -s vX.Y.Z -m "Release vX.Y.Z"`.
5. GitHub Actions automatically publishes the release.

---

## License

By contributing, you agree that your contributions will be licensed under the [Apache License 2.0](LICENSE).

You must add the following header to every new `.go` file:

```go
// Copyright 2024 The go-crazy-tools Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
```
