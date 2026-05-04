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

// Package plugin defines the Plugin interface and a lifecycle Manager for
// registering, initialising, starting, and gracefully stopping stateful
// application components.
//
// Plugins are the primary mechanism for wiring together long-lived
// dependencies such as database clients, caches, gRPC servers, and
// background workers.
//
// # Plugin Lifecycle
//
//	Init(ctx)  → component is configured and validated
//	Start(ctx) → component begins accepting work
//	Stop(ctx)  → component drains and releases resources
//
// # Quick Start
//
//	mgr := plugin.NewManager()
//	mgr.Register(myPlugin)
//
//	if err := mgr.InitAll(ctx); err != nil { ... }
//	if err := mgr.StartAll(ctx); err != nil { ... }
//	defer mgr.StopAll(ctx)
package plugin
