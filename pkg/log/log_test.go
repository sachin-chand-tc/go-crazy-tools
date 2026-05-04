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

package log_test

import (
	"log/slog"
	"testing"

	pkglog "github.com/sachin-chand-tc/go-crazy-tools/pkg/log"
)

func TestNoop_DoesNotPanic(t *testing.T) {
	t.Parallel()

	l := pkglog.Noop()
	l.Info("msg", "key", "value")
	l.Warn("msg")
	l.Error("msg")
	l.Debug("msg")
}

func TestStdLogger_DoesNotPanic(t *testing.T) {
	t.Parallel()

	l := pkglog.NewStdLogger(slog.Default())
	l.Info("info message", "key", "val")
	l.Warn("warn message")
	l.Error("error message")
	l.Debug("debug message")
}

func TestTestLogger_CapturesMessages(t *testing.T) {
	t.Parallel()

	tl := &pkglog.TestLogger{}
	tl.Info("hello")
	tl.Warn("world")

	if len(tl.Lines) != 2 {
		t.Fatalf("Lines: got %d, want 2", len(tl.Lines))
	}
}
