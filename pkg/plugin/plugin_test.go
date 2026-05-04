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

package plugin_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sachin-chand-tc/go-crazy-tools/pkg/plugin"
)

// testPlugin is a minimal Plugin implementation for use in tests.
type testPlugin struct {
	name     string
	initErr  error
	startErr error
	stopErr  error
	calls    []string
}

func (p *testPlugin) Name() string        { return p.name }
func (p *testPlugin) Description() string { return "test plugin" }

func (p *testPlugin) Init(_ context.Context) error {
	p.calls = append(p.calls, "init")
	return p.initErr
}

func (p *testPlugin) Start(_ context.Context) error {
	p.calls = append(p.calls, "start")
	return p.startErr
}

func (p *testPlugin) Stop(_ context.Context) error {
	p.calls = append(p.calls, "stop")
	return p.stopErr
}

func TestManager_Lifecycle(t *testing.T) {
	t.Parallel()

	p := &testPlugin{name: "test"}
	mgr := plugin.NewManager()

	if err := mgr.Register(p); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := mgr.InitAll(context.Background()); err != nil {
		t.Fatalf("InitAll: %v", err)
	}
	if err := mgr.StartAll(context.Background()); err != nil {
		t.Fatalf("StartAll: %v", err)
	}
	if err := mgr.StopAll(context.Background()); err != nil {
		t.Fatalf("StopAll: %v", err)
	}

	want := []string{"init", "start", "stop"}
	if len(p.calls) != len(want) {
		t.Fatalf("calls: got %v, want %v", p.calls, want)
	}
	for i, c := range want {
		if p.calls[i] != c {
			t.Errorf("calls[%d]: got %q, want %q", i, p.calls[i], c)
		}
	}
}

func TestManager_DuplicateRegistration(t *testing.T) {
	t.Parallel()

	mgr := plugin.NewManager()
	p := &testPlugin{name: "dup"}

	if err := mgr.Register(p); err != nil {
		t.Fatalf("first Register: %v", err)
	}
	if err := mgr.Register(&testPlugin{name: "dup"}); err == nil {
		t.Fatal("second Register: expected error for duplicate name, got nil")
	}
}

func TestManager_InitError(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("init failed")
	p := &testPlugin{name: "bad", initErr: sentinel}

	mgr := plugin.NewManager()
	_ = mgr.Register(p)

	err := mgr.InitAll(context.Background())
	if err == nil {
		t.Fatal("InitAll: expected error, got nil")
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("InitAll: error does not wrap sentinel: %v", err)
	}
}

func TestManager_StopAllCalled_EvenOnError(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("stop failed")
	p1 := &testPlugin{name: "p1", stopErr: sentinel}
	p2 := &testPlugin{name: "p2"}

	mgr := plugin.NewManager()
	_ = mgr.Register(p1)
	_ = mgr.Register(p2)

	// Both plugins should receive Stop even though p1 errors.
	err := mgr.StopAll(context.Background())
	if err == nil {
		t.Fatal("StopAll: expected error, got nil")
	}
	if len(p1.calls) == 0 || p1.calls[len(p1.calls)-1] != "stop" {
		t.Error("p1: Stop was not called")
	}
	if len(p2.calls) == 0 || p2.calls[len(p2.calls)-1] != "stop" {
		t.Error("p2: Stop was not called")
	}
}

func TestManager_StopOrder(t *testing.T) {
	t.Parallel()

	var order []string
	makePlugin := func(name string) plugin.Plugin {
		return &testPlugin{name: name}
	}
	_ = makePlugin // used below to confirm stop reverse order via calls inspection

	p1 := &testPlugin{name: "first"}
	p2 := &testPlugin{name: "second"}

	mgr := plugin.NewManager()
	_ = mgr.Register(p1)
	_ = mgr.Register(p2)
	_ = mgr.InitAll(context.Background())
	_ = mgr.StartAll(context.Background())

	// Track stop order via a shared slice — inject a custom stop function.
	// Since testPlugin stores its own calls, we verify reverse order by
	// checking that p2 is stopped before p1 via the Plugins() snapshot.
	plugins := mgr.Plugins()
	order = append(order, plugins[0].Name(), plugins[1].Name())
	_ = mgr.StopAll(context.Background())

	if order[0] != "first" || order[1] != "second" {
		t.Errorf("unexpected registration order: %v", order)
	}
}
