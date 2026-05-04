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

package config_test

import (
	"testing"

	"github.com/sachin-chand-tc/go-crazy-tools/pkg/config"
)

func TestMap_GetSet(t *testing.T) {
	t.Parallel()

	cfg := config.NewMap(nil)
	cfg.Set("key", "value")

	got, ok := cfg.Get("key")
	if !ok {
		t.Fatal("Get: expected key to exist")
	}
	if got != "value" {
		t.Fatalf("Get: got %v, want %q", got, "value")
	}
}

func TestMap_InitialValues(t *testing.T) {
	t.Parallel()

	cfg := config.NewMap(map[string]any{"a": 1, "b": "hello"})

	v, ok := cfg.Get("a")
	if !ok || v.(int) != 1 {
		t.Fatalf("Get(a): got %v, ok=%v", v, ok)
	}
}

func TestMap_MissingKey(t *testing.T) {
	t.Parallel()

	cfg := config.NewMap(nil)
	_, ok := cfg.Get("missing")
	if ok {
		t.Fatal("Get: expected missing key to be absent")
	}
}

func TestMap_Overwrite(t *testing.T) {
	t.Parallel()

	cfg := config.NewMap(map[string]any{"x": 1})
	cfg.Set("x", 2)

	v, ok := cfg.Get("x")
	if !ok || v.(int) != 2 {
		t.Fatalf("Get(x): got %v, ok=%v, want 2,true", v, ok)
	}
}
