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

// Package errors provides opinionated error types and helpers for creating,
// wrapping, and inspecting errors with a semantic Kind taxonomy.
//
// The Kind type enables callers to programmatically branch on error semantics
// (e.g., KindNotFound → return 404) without parsing error strings.
// All errors are fully compatible with the standard library errors.Is and
// errors.As functions.
//
// # Quick Start
//
//	var ErrNotFound = errors.New(errors.KindNotFound, "user not found")
//
//	if errors.IsKind(err, errors.KindNotFound) {
//	    http.Error(w, "not found", http.StatusNotFound)
//	}
package errors
