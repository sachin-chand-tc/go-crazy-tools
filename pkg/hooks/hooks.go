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

package hooks

import (
	"context"
	"sync"
	"sync/atomic"
)

// Event carries the data published to the bus.
type Event struct {
	// Topic is a dot-separated identifier for the event kind,
	// e.g. "plugin.started", "request.completed".
	Topic string

	// Payload carries optional event-specific data.
	// Callers should document the concrete type used for each topic.
	Payload any
}

// HandlerFunc is the signature of a subscriber callback.
// Returning an error signals that the subscriber failed; for async subscribers
// the error is forwarded to the bus error handler.
type HandlerFunc func(ctx context.Context, e Event) error

// busOptions holds configuration for a Bus.
type busOptions struct {
	errorHandler func(topic string, err error)
}

// Option configures a Bus.
type Option func(*busOptions)

// WithErrorHandler sets the function called when an async subscriber returns
// an error. The default handler silently discards errors.
func WithErrorHandler(fn func(topic string, err error)) Option {
	return func(o *busOptions) { o.errorHandler = fn }
}

// Bus is a thread-safe, in-process event bus.
// The zero value is not usable; use NewBus to construct an instance.
type Bus struct {
	mu   sync.RWMutex
	subs map[string][]subscription
	opts busOptions
}

type subscription struct {
	id    uint64
	async bool
	fn    HandlerFunc
}

var globalID atomic.Uint64

// NewBus returns a new Bus ready for use.
func NewBus(opts ...Option) *Bus {
	o := busOptions{errorHandler: func(_ string, _ error) {}}
	for _, opt := range opts {
		opt(&o)
	}
	return &Bus{
		subs: make(map[string][]subscription),
		opts: o,
	}
}

// Subscribe registers fn as a synchronous subscriber for topic.
// It returns an unsubscribe function that, when called, removes the
// subscription.
func (b *Bus) Subscribe(topic string, fn HandlerFunc) (unsubscribe func()) {
	return b.register(topic, fn, false)
}

// SubscribeAsync registers fn as an asynchronous subscriber for topic.
// The subscriber is invoked in a new goroutine; errors are forwarded to the
// bus error handler.
func (b *Bus) SubscribeAsync(topic string, fn HandlerFunc) (unsubscribe func()) {
	return b.register(topic, fn, true)
}

func (b *Bus) register(topic string, fn HandlerFunc, async bool) func() {
	b.mu.Lock()
	defer b.mu.Unlock()

	globalID.Add(1)
	id := globalID.Load()
	b.subs[topic] = append(b.subs[topic], subscription{id: id, async: async, fn: fn})

	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		subs := b.subs[topic]
		for i, s := range subs {
			if s.id == id {
				b.subs[topic] = append(subs[:i], subs[i+1:]...)
				return
			}
		}
	}
}

// Publish delivers e to all subscribers registered for e.Topic.
// Synchronous subscribers are called in the calling goroutine in registration
// order; the first sync error is returned. Async subscribers run in their own
// goroutines; their errors are forwarded to the error handler.
func (b *Bus) Publish(ctx context.Context, e Event) error {
	b.mu.RLock()
	subs := make([]subscription, len(b.subs[e.Topic]))
	copy(subs, b.subs[e.Topic])
	b.mu.RUnlock()

	for _, s := range subs {
		if s.async {
			go func(sub subscription) {
				if err := sub.fn(ctx, e); err != nil {
					b.opts.errorHandler(e.Topic, err)
				}
			}(s)
		} else {
			if err := s.fn(ctx, e); err != nil {
				return err
			}
		}
	}
	return nil
}
