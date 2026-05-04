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

// Package log defines a minimal Logger interface and two reference
// implementations: NoopLogger (discards all output) and StdLogger (writes to
// os.Stderr using the standard library log/slog package).
//
// The interface is intentionally narrow so that any structured logging library
// (slog, zap, zerolog, logrus) can be adapted with a thin wrapper.
//
// # Quick Start
//
//	// In production code, accept a log.Logger — not a concrete type.
//	func NewServer(l log.Logger) *Server { ... }
//
//	// Wire in the standard adapter:
//	srv := NewServer(log.NewStdLogger(slog.Default()))
//
//	// Or silence output in tests:
//	srv := NewServer(log.Noop())
package log
