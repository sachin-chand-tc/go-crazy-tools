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

// Command plugin demonstrates plugin registration and lifecycle management
// in go-crazy-tools.
//
// It shows how to:
//   - implement the plugin.Plugin interface
//   - register plugins with a plugin.Manager
//   - run the Init → Start → Stop lifecycle
//   - wire a structured logger using the log.Logger interface
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/sachin-chand-tc/go-crazy-tools/pkg/log"
	"github.com/sachin-chand-tc/go-crazy-tools/pkg/plugin"
)

// ── Example plugins ───────────────────────────────────────────────────────────

// databasePlugin simulates a database connection plugin.
type databasePlugin struct {
	dsn string
}

func (p *databasePlugin) Name() string        { return "db.postgres" }
func (p *databasePlugin) Description() string { return "PostgreSQL database connection pool." }

func (p *databasePlugin) Init(_ context.Context) error {
	fmt.Printf("  [db] connecting to %s\n", p.dsn)
	return nil
}

func (p *databasePlugin) Start(_ context.Context) error {
	fmt.Println("  [db] connection pool ready")
	return nil
}

func (p *databasePlugin) Stop(_ context.Context) error {
	fmt.Println("  [db] closing connection pool")
	return nil
}

// cachePlugin simulates an in-memory cache plugin.
type cachePlugin struct{}

func (cachePlugin) Name() string        { return "cache.memory" }
func (cachePlugin) Description() string { return "In-memory LRU cache." }

func (cachePlugin) Init(_ context.Context) error {
	fmt.Println("  [cache] initialised")
	return nil
}

func (cachePlugin) Start(_ context.Context) error {
	fmt.Println("  [cache] ready")
	return nil
}

func (cachePlugin) Stop(_ context.Context) error {
	fmt.Println("  [cache] flushed and stopped")
	return nil
}

// ── Main ──────────────────────────────────────────────────────────────────────

func main() {
	ctx := context.Background()
	logger := log.NewStdLogger(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	mgr := plugin.NewManager(plugin.WithLogger(logger))

	plugins := []plugin.Plugin{
		&databasePlugin{dsn: "postgres://localhost:5432/mydb"},
		cachePlugin{},
	}

	for _, p := range plugins {
		if err := mgr.Register(p); err != nil {
			fmt.Fprintln(os.Stderr, "register:", err)
			os.Exit(1)
		}
	}

	fmt.Println("=== Init ===")
	if err := mgr.InitAll(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "init:", err)
		os.Exit(1)
	}

	fmt.Println("\n=== Start ===")
	if err := mgr.StartAll(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "start:", err)
		os.Exit(1)
	}

	fmt.Println("\n=== Stop (reverse order) ===")
	if err := mgr.StopAll(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "stop:", err)
		os.Exit(1)
	}

	fmt.Println("\nAll plugins shut down cleanly.")
}
