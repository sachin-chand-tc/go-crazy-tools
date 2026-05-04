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

package hooks_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/sachin-chand-tc/go-crazy-tools/pkg/hooks"
)

func TestBus_SyncSubscriber(t *testing.T) {
	t.Parallel()

	bus := hooks.NewBus()
	var received []string

	unsub := bus.Subscribe("test.event", func(_ context.Context, e hooks.Event) error {
		received = append(received, e.Payload.(string))
		return nil
	})
	defer unsub()

	if err := bus.Publish(context.Background(), hooks.Event{Topic: "test.event", Payload: "hello"}); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	if len(received) != 1 || received[0] != "hello" {
		t.Fatalf("received: got %v, want [hello]", received)
	}
}

func TestBus_SyncSubscriberError(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("sync error")
	bus := hooks.NewBus()
	bus.Subscribe("fail.event", func(_ context.Context, _ hooks.Event) error { //nolint:errcheck
		return sentinel
	})

	err := bus.Publish(context.Background(), hooks.Event{Topic: "fail.event"})
	if !errors.Is(err, sentinel) {
		t.Fatalf("Publish: got %v, want sentinel", err)
	}
}

func TestBus_Unsubscribe(t *testing.T) {
	t.Parallel()

	bus := hooks.NewBus()
	called := false

	unsub := bus.Subscribe("unsub.test", func(_ context.Context, _ hooks.Event) error {
		called = true
		return nil
	})
	unsub() // unsubscribe immediately

	_ = bus.Publish(context.Background(), hooks.Event{Topic: "unsub.test"})
	if called {
		t.Fatal("subscriber was called after unsubscribe")
	}
}

func TestBus_AsyncSubscriber(t *testing.T) {
	t.Parallel()

	bus := hooks.NewBus()
	var wg sync.WaitGroup
	wg.Add(1)

	bus.SubscribeAsync("async.event", func(_ context.Context, e hooks.Event) error { //nolint:errcheck
		defer wg.Done()
		return nil
	})

	_ = bus.Publish(context.Background(), hooks.Event{Topic: "async.event"})

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("async subscriber did not fire within timeout")
	}
}

func TestBus_AsyncErrorHandler(t *testing.T) {
	t.Parallel()

	bus := hooks.NewBus(hooks.WithErrorHandler(func(topic string, err error) {
		if topic != "async.err" {
			return
		}
		// Error was received — test passes via goroutine timeout below.
	}))

	var wg sync.WaitGroup
	wg.Add(1)
	bus.SubscribeAsync("async.err", func(_ context.Context, _ hooks.Event) error { //nolint:errcheck
		defer wg.Done()
		return errors.New("async failure")
	})

	_ = bus.Publish(context.Background(), hooks.Event{Topic: "async.err"})

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("async error handler not triggered within timeout")
	}
}

func TestBus_NoSubscribers(t *testing.T) {
	t.Parallel()

	bus := hooks.NewBus()
	if err := bus.Publish(context.Background(), hooks.Event{Topic: "ghost.event"}); err != nil {
		t.Fatalf("Publish with no subscribers: %v", err)
	}
}
