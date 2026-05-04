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

package toolkit_test

import (
	"testing"

	"github.com/sachin-chand-tc/go-crazy-tools/pkg/toolkit"
)

// simpleTool is a minimal Tool implementation used only in tests.
type simpleTool struct {
	name string
	desc string
}

func (s *simpleTool) Name() string        { return s.name }
func (s *simpleTool) Description() string { return s.desc }

func TestRegistry_RegisterAndGet(t *testing.T) {
	t.Parallel()

	reg := toolkit.NewRegistry()
	tool := &simpleTool{name: "test.tool", desc: "A test tool."}

	if err := reg.Register(tool); err != nil {
		t.Fatalf("Register: unexpected error: %v", err)
	}

	got, ok := reg.Get("test.tool")
	if !ok {
		t.Fatal("Get: expected tool to be present")
	}
	if got.Name() != "test.tool" {
		t.Fatalf("Get: name = %q, want %q", got.Name(), "test.tool")
	}
}

func TestRegistry_DuplicateRegistration(t *testing.T) {
	t.Parallel()

	reg := toolkit.NewRegistry()
	tool := &simpleTool{name: "dupe", desc: "First."}

	if err := reg.Register(tool); err != nil {
		t.Fatalf("first Register: unexpected error: %v", err)
	}
	if err := reg.Register(&simpleTool{name: "dupe", desc: "Second."}); err == nil {
		t.Fatal("second Register: expected error for duplicate name, got nil")
	}
}

func TestRegistry_All(t *testing.T) {
	t.Parallel()

	reg := toolkit.NewRegistry()
	_ = reg.Register(&simpleTool{name: "a", desc: "A."})
	_ = reg.Register(&simpleTool{name: "b", desc: "B."})

	all := reg.All()
	if len(all) != 2 {
		t.Fatalf("All: got %d tools, want 2", len(all))
	}
	if reg.Len() != 2 {
		t.Fatalf("Len: got %d, want 2", reg.Len())
	}
}

func TestRegistry_MissingTool(t *testing.T) {
	t.Parallel()

	reg := toolkit.NewRegistry()
	_, ok := reg.Get("nonexistent")
	if ok {
		t.Fatal("Get: expected absent tool, got present")
	}
}

// Example demonstrates registering a tool and looking it up by name.
func Example() {
	reg := toolkit.NewRegistry()
	_ = reg.Register(&simpleTool{name: "example.noop", desc: "Does nothing."})

	t, ok := reg.Get("example.noop")
	if ok {
		_ = t.Description() // "Does nothing."
	}
}
