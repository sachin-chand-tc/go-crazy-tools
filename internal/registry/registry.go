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

// Package registry provides a generic, thread-safe key/value registry used
// internally by public packages. It is intentionally unexported so that the
// implementation details remain hidden from callers.
//
// Public packages build domain-specific registries on top of this one rather
// than duplicating the concurrency primitives themselves.
package registry

import (
	"fmt"
	"sync"
)

// Registry is a generic, thread-safe store that maps string keys to values of
// type V. The zero value is not usable; use New to construct an instance.
type Registry[V any] struct {
	mu    sync.RWMutex
	items map[string]V
}

// New returns an initialised Registry ready for use.
func New[V any]() *Registry[V] {
	return &Registry[V]{items: make(map[string]V)}
}

// Register stores value under key. It returns an error if the key is already
// registered, preventing accidental overwrites in concurrent environments.
func (r *Registry[V]) Register(key string, value V) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[key]; exists {
		return fmt.Errorf("registry: key %q is already registered", key)
	}
	r.items[key] = value
	return nil
}

// Get retrieves the value stored under key. The second return value reports
// whether the key was found.
func (r *Registry[V]) Get(key string) (V, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.items[key]
	return v, ok
}

// All returns a snapshot of all values in the registry. The order is not
// guaranteed. Modifications to the returned slice do not affect the registry.
func (r *Registry[V]) All() []V {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]V, 0, len(r.items))
	for _, v := range r.items {
		out = append(out, v)
	}
	return out
}

// Keys returns a snapshot of all keys in the registry.
func (r *Registry[V]) Keys() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	keys := make([]string, 0, len(r.items))
	for k := range r.items {
		keys = append(keys, k)
	}
	return keys
}

// Len returns the number of items in the registry.
func (r *Registry[V]) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items)
}
