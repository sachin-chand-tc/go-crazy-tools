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

package config

import "sync"

// Provider is the minimal interface for reading and writing configuration
// values. Implementations must be safe for concurrent use.
type Provider interface {
	// Get returns the value stored under key and reports whether it was found.
	Get(key string) (any, bool)

	// Set stores value under key, overwriting any existing value.
	Set(key string, value any)
}

// Map is a thread-safe, in-memory Provider backed by a Go map.
// It is suitable for testing, defaults, and simple applications.
// The zero value is not usable; use NewMap to construct an instance.
type Map struct {
	mu   sync.RWMutex
	data map[string]any
}

// NewMap returns a Map initialised with the provided key/value pairs.
// Pass nil or an empty map for an empty provider.
func NewMap(initial map[string]any) *Map {
	m := &Map{data: make(map[string]any, len(initial))}
	for k, v := range initial {
		m.data[k] = v
	}
	return m
}

// Get returns the value for key and true if found, or nil and false otherwise.
func (m *Map) Get(key string) (any, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.data[key]
	return v, ok
}

// Set stores value under key, overwriting any existing value.
func (m *Map) Set(key string, value any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = value
}
