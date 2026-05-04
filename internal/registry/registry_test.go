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

package registry_test

import (
	"testing"

	"github.com/sachin-chand-tc/go-crazy-tools/internal/registry"
)

func TestRegistry_RegisterAndGet(t *testing.T) {
	t.Parallel()

	reg := registry.New[string]()
	if err := reg.Register("foo", "bar"); err != nil {
		t.Fatalf("Register: unexpected error: %v", err)
	}

	got, ok := reg.Get("foo")
	if !ok {
		t.Fatal("Get: expected key to exist")
	}
	if got != "bar" {
		t.Fatalf("Get: got %q, want %q", got, "bar")
	}
}

func TestRegistry_DuplicateKey(t *testing.T) {
	t.Parallel()

	reg := registry.New[int]()
	if err := reg.Register("n", 1); err != nil {
		t.Fatalf("first Register: unexpected error: %v", err)
	}
	if err := reg.Register("n", 2); err == nil {
		t.Fatal("second Register: expected error for duplicate key, got nil")
	}
}

func TestRegistry_All(t *testing.T) {
	t.Parallel()

	reg := registry.New[int]()
	_ = reg.Register("a", 1)
	_ = reg.Register("b", 2)
	_ = reg.Register("c", 3)

	if reg.Len() != 3 {
		t.Fatalf("Len: got %d, want 3", reg.Len())
	}

	all := reg.All()
	if len(all) != 3 {
		t.Fatalf("All: got %d items, want 3", len(all))
	}
}

func TestRegistry_MissingKey(t *testing.T) {
	t.Parallel()

	reg := registry.New[string]()
	_, ok := reg.Get("missing")
	if ok {
		t.Fatal("Get: expected key to be absent")
	}
}
