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

package plugin

import (
	"context"
	"fmt"

	"github.com/sachin-chand-tc/go-crazy-tools/pkg/log"
)

// Plugin defines the lifecycle contract for a managed application component.
// Each method must honour context cancellation and deadlines.
type Plugin interface {
	// Name returns the unique, stable identifier for this plugin.
	Name() string

	// Description returns a one-line human-readable summary of the plugin.
	Description() string

	// Init is called once during startup to configure and validate the plugin.
	// Heavy I/O (e.g., dialling a database) should happen here so that
	// misconfiguration is caught before the application starts serving traffic.
	Init(ctx context.Context) error

	// Start is called after all plugins have been successfully initialised.
	// It should begin accepting work (e.g., start a background goroutine).
	Start(ctx context.Context) error

	// Stop is called during graceful shutdown. It must drain in-flight work
	// and release all resources before the context deadline expires.
	Stop(ctx context.Context) error
}

// managerOptions holds configuration for a Manager.
type managerOptions struct {
	logger log.Logger
}

// Option configures a Manager.
type Option func(*managerOptions)

// WithLogger sets the logger the Manager uses for lifecycle events.
func WithLogger(l log.Logger) Option {
	return func(o *managerOptions) { o.logger = l }
}

// Manager holds a collection of Plugins and coordinates their lifecycle.
// Plugins are initialised, started, and stopped in registration order.
//
// The zero value is not usable; use NewManager to construct an instance.
type Manager struct {
	plugins []Plugin
	opts    managerOptions
}

// NewManager returns a Manager configured with the provided options.
func NewManager(opts ...Option) *Manager {
	o := managerOptions{logger: log.Noop()}
	for _, opt := range opts {
		opt(&o)
	}
	return &Manager{opts: o}
}

// Register adds p to the manager. Plugins with the same name may not be
// registered twice; Register returns an error in that case.
func (m *Manager) Register(p Plugin) error {
	for _, existing := range m.plugins {
		if existing.Name() == p.Name() {
			return fmt.Errorf("plugin %q is already registered", p.Name())
		}
	}
	m.plugins = append(m.plugins, p)
	return nil
}

// InitAll calls Init on every registered plugin in registration order.
// It stops and returns the first error encountered.
func (m *Manager) InitAll(ctx context.Context) error {
	for _, p := range m.plugins {
		m.opts.logger.Info("initialising plugin", "plugin", p.Name())
		if err := p.Init(ctx); err != nil {
			return fmt.Errorf("plugin %q init: %w", p.Name(), err)
		}
	}
	return nil
}

// StartAll calls Start on every registered plugin in registration order.
// It stops and returns the first error encountered.
func (m *Manager) StartAll(ctx context.Context) error {
	for _, p := range m.plugins {
		m.opts.logger.Info("starting plugin", "plugin", p.Name())
		if err := p.Start(ctx); err != nil {
			return fmt.Errorf("plugin %q start: %w", p.Name(), err)
		}
	}
	return nil
}

// StopAll calls Stop on every registered plugin in reverse registration order.
// All errors are collected and returned as a single combined error so that all
// plugins receive a Stop call even if earlier ones fail.
func (m *Manager) StopAll(ctx context.Context) error {
	var errs []error
	for i := len(m.plugins) - 1; i >= 0; i-- {
		p := m.plugins[i]
		m.opts.logger.Info("stopping plugin", "plugin", p.Name())
		if err := p.Stop(ctx); err != nil {
			errs = append(errs, fmt.Errorf("plugin %q stop: %w", p.Name(), err))
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return joinErrors(errs)
}

// Plugins returns a snapshot of the registered plugins in registration order.
func (m *Manager) Plugins() []Plugin {
	out := make([]Plugin, len(m.plugins))
	copy(out, m.plugins)
	return out
}

// joinErrors combines multiple errors into a single error string.
func joinErrors(errs []error) error {
	msg := ""
	for i, e := range errs {
		if i > 0 {
			msg += "; "
		}
		msg += e.Error()
	}
	return fmt.Errorf("%s", msg) //nolint:goerr113
}
