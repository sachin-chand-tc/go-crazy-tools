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

package log

import (
	"fmt"
	"log/slog"
	"sync"
)

// Logger is the minimal structured logging interface used throughout
// go-crazy-tools. Each method accepts a message and alternating key/value pairs
// following the same convention as log/slog.
type Logger interface {
	// Info logs a message at INFO level.
	Info(msg string, args ...any)
	// Warn logs a message at WARN level.
	Warn(msg string, args ...any)
	// Error logs a message at ERROR level.
	Error(msg string, args ...any)
	// Debug logs a message at DEBUG level.
	Debug(msg string, args ...any)
}

// ── Noop ──────────────────────────────────────────────────────────────────────

type noopLogger struct{}

// Noop returns a Logger that discards all output.
// It is useful in tests and as a safe default.
func Noop() Logger { return &noopLogger{} }

func (noopLogger) Info(_ string, _ ...any)  {}
func (noopLogger) Warn(_ string, _ ...any)  {}
func (noopLogger) Error(_ string, _ ...any) {}
func (noopLogger) Debug(_ string, _ ...any) {}

// ── StdLogger ─────────────────────────────────────────────────────────────────

// StdLogger adapts a *log/slog.Logger to the Logger interface.
type StdLogger struct{ l *slog.Logger }

// NewStdLogger returns a Logger backed by the provided *slog.Logger.
func NewStdLogger(l *slog.Logger) Logger {
	if l == nil {
		panic("log: NewStdLogger called with nil *slog.Logger")
	}
	return &StdLogger{l: l}
}

func (s *StdLogger) Info(msg string, args ...any)  { s.l.Info(msg, args...) }
func (s *StdLogger) Warn(msg string, args ...any)  { s.l.Warn(msg, args...) }
func (s *StdLogger) Error(msg string, args ...any) { s.l.Error(msg, args...) }
func (s *StdLogger) Debug(msg string, args ...any) { s.l.Debug(msg, args...) }

// ── TestLogger ────────────────────────────────────────────────────────────────

// TestLogger is a Logger that captures log messages for use in tests.
// It is safe for concurrent use.
type TestLogger struct {
	mu    sync.Mutex
	Lines []string
}

// Info captures an info message.
func (tl *TestLogger) Info(msg string, args ...any) {
	tl.mu.Lock()
	defer tl.mu.Unlock()
	tl.Lines = append(tl.Lines, fmt.Sprintf("[INFO] "+msg, args...))
}

// Warn captures a warn message.
func (tl *TestLogger) Warn(msg string, args ...any) {
	tl.mu.Lock()
	defer tl.mu.Unlock()
	tl.Lines = append(tl.Lines, fmt.Sprintf("[WARN] "+msg, args...))
}

// Error captures an error message.
func (tl *TestLogger) Error(msg string, args ...any) {
	tl.mu.Lock()
	defer tl.mu.Unlock()
	tl.Lines = append(tl.Lines, fmt.Sprintf("[ERROR] "+msg, args...))
}

// Debug captures a debug message.
func (tl *TestLogger) Debug(msg string, args ...any) {
	tl.mu.Lock()
	defer tl.mu.Unlock()
	tl.Lines = append(tl.Lines, fmt.Sprintf("[DEBUG] "+msg, args...))
}
