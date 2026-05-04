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

package toolkit

import (
	"github.com/sachin-chand-tc/go-crazy-tools/internal/registry"
)

// Tool is the minimal interface that every toolkit tool must implement.
//
// Names should be dot-separated identifiers that describe the tool's domain
// and function, e.g. "cache.redis", "auth.jwt", "ratelimit.token-bucket".
// Names must be unique within a Registry.
type Tool interface {
	// Name returns the unique, stable identifier for this tool.
	// It must not change across versions of the same tool.
	Name() string

	// Description returns a human-readable (and machine-readable) one-line
	// summary of what the tool does. It is used for documentation, logging,
	// and AI function-calling manifests.
	Description() string
}

// Registry is a thread-safe collection of named Tools.
// The zero value is not usable; use NewRegistry to construct an instance.
type Registry struct {
	inner *registry.Registry[Tool]
}

// NewRegistry returns a new, empty Registry ready for use.
func NewRegistry() *Registry {
	return &Registry{inner: registry.New[Tool]()}
}

// Register adds t to the registry. It returns an error if a tool with the
// same name has already been registered.
func (r *Registry) Register(t Tool) error {
	return r.inner.Register(t.Name(), t)
}

// Get retrieves the Tool registered under name. The second return value
// reports whether the name was found.
func (r *Registry) Get(name string) (Tool, bool) {
	return r.inner.Get(name)
}

// All returns a snapshot of all tools currently in the registry.
// The order is not guaranteed.
func (r *Registry) All() []Tool {
	return r.inner.All()
}

// Len returns the number of tools in the registry.
func (r *Registry) Len() int {
	return r.inner.Len()
}
