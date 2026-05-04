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

package errors_test

import (
	stderrors "errors"
	"testing"

	"github.com/sachin-chand-tc/go-crazy-tools/pkg/errors"
)

func TestNew_ErrorMessage(t *testing.T) {
	t.Parallel()

	err := errors.New(errors.KindNotFound, "user not found")
	if err.Error() != "user not found" {
		t.Fatalf("Error(): got %q, want %q", err.Error(), "user not found")
	}
	if err.Kind() != errors.KindNotFound {
		t.Fatalf("Kind(): got %q, want %q", err.Kind(), errors.KindNotFound)
	}
}

func TestWrap_UnwrapsChain(t *testing.T) {
	t.Parallel()

	cause := stderrors.New("root cause")
	wrapped := errors.Wrap(errors.KindInternal, "operation failed", cause)

	if !stderrors.Is(wrapped, cause) {
		t.Fatal("errors.Is: wrapped does not contain cause")
	}
}

func TestIsKind(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		err     error
		kind    errors.Kind
		wantHit bool
	}{
		{
			name:    "direct match",
			err:     errors.New(errors.KindNotFound, "missing"),
			kind:    errors.KindNotFound,
			wantHit: true,
		},
		{
			name:    "no match",
			err:     errors.New(errors.KindInternal, "boom"),
			kind:    errors.KindNotFound,
			wantHit: false,
		},
		{
			name:    "wrapped match",
			err:     errors.Wrap(errors.KindTimeout, "deadline", errors.New(errors.KindInternal, "inner")),
			kind:    errors.KindTimeout,
			wantHit: true,
		},
		{
			name:    "nil error",
			err:     nil,
			kind:    errors.KindUnknown,
			wantHit: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := errors.IsKind(tt.err, tt.kind)
			if got != tt.wantHit {
				t.Errorf("IsKind: got %v, want %v", got, tt.wantHit)
			}
		})
	}
}

func TestKindOf_ReturnsUnknown(t *testing.T) {
	t.Parallel()

	k := errors.KindOf(stderrors.New("plain error"))
	if k != errors.KindUnknown {
		t.Fatalf("KindOf: got %q, want %q", k, errors.KindUnknown)
	}
}

func TestKindOf_ReturnsKind(t *testing.T) {
	t.Parallel()

	err := errors.New(errors.KindForbidden, "nope")
	if errors.KindOf(err) != errors.KindForbidden {
		t.Fatalf("KindOf: got %q, want %q", errors.KindOf(err), errors.KindForbidden)
	}
}

func TestWrapf(t *testing.T) {
	t.Parallel()

	cause := stderrors.New("root")
	err := errors.Wrapf(errors.KindInvalid, cause, "field %s: %d", "age", -1)
	if err.Error() != "field age: -1: root" {
		t.Fatalf("Error(): got %q", err.Error())
	}
}
