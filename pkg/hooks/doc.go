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

// Package hooks provides an in-process synchronous/asynchronous event bus
// for lifecycle and domain events.
//
// The Bus decouples event producers from consumers — a plugin can publish
// "started" without knowing which other components care about that event.
// Subscribers receive an Event value containing the topic and an optional
// payload.
//
// Synchronous subscribers (Subscribe) are called in the goroutine that
// publishes the event. Asynchronous subscribers (SubscribeAsync) are called
// in their own goroutine.
//
// # Quick Start
//
//	bus := hooks.NewBus()
//
//	unsub := bus.Subscribe("app.started", func(ctx context.Context, e hooks.Event) error {
//	    fmt.Println("app started:", e.Payload)
//	    return nil
//	})
//	defer unsub()
//
//	bus.Publish(ctx, hooks.Event{Topic: "app.started", Payload: "v1"})
package hooks
