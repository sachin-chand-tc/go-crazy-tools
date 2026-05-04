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

// Package config defines the Provider interface and a Map-backed in-memory
// implementation for application configuration.
//
// The Provider abstraction allows callers to swap in Viper, environment
// variables, Vault, or any other configuration source without changing
// call sites.
//
// # Quick Start
//
//	cfg := config.NewMap(map[string]any{
//	    "redis.addr": "localhost:6379",
//	    "log.level":  "info",
//	})
//
//	addr, ok := cfg.Get("redis.addr")
//	if ok {
//	    fmt.Println(addr)
//	}
package config
