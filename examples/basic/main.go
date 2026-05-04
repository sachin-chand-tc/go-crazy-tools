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

// Command basic demonstrates the minimal usage of the go-crazy-tools toolkit.
//
// It shows how to:
//   - define a Tool that satisfies the toolkit.Tool interface
//   - register tools into a toolkit.Registry
//   - look up a tool by name
//   - list all registered tools (suitable for AI manifest generation)
package main

import (
	"fmt"
	"os"

	"github.com/sachin-chand-tc/go-crazy-tools/pkg/toolkit"
)

// greetTool is a trivial Tool that echoes a greeting.
type greetTool struct{}

func (greetTool) Name() string        { return "example.greet" }
func (greetTool) Description() string { return "Prints a greeting to stdout." }

// echocTool is another trivial Tool included to demonstrate multi-tool
// registration and listing.
type echoTool struct{}

func (echoTool) Name() string        { return "example.echo" }
func (echoTool) Description() string { return "Echoes its input back to the caller." }

func main() {
	reg := toolkit.NewRegistry()

	// Register all tools.
	for _, t := range []toolkit.Tool{greetTool{}, echoTool{}} {
		if err := reg.Register(t); err != nil {
			fmt.Fprintln(os.Stderr, "register:", err)
			os.Exit(1)
		}
	}

	// Look up a specific tool.
	t, ok := reg.Get("example.greet")
	if !ok {
		fmt.Fprintln(os.Stderr, "tool not found")
		os.Exit(1)
	}
	fmt.Printf("Found tool: %s — %s\n", t.Name(), t.Description())

	// List all tools (useful for generating AI function-calling manifests).
	fmt.Println("\nAll registered tools:")
	for _, tool := range reg.All() {
		fmt.Printf("  • %-22s %s\n", tool.Name(), tool.Description())
	}
}
