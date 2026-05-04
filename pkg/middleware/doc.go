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

// Package middleware provides a generic, type-safe middleware chain for
// composing request/response handlers.
//
// The chain is applicable to any flow where a request is transformed into a
// response — HTTP handlers, RPC calls, CLI command invocations, and AI tool
// calls are all natural fits.
//
// Middleware is applied in the order it is declared (outermost first), which
// matches the mental model of HTTP middleware stacks.
//
// # Quick Start
//
//	chain := middleware.NewChain(
//	    loggingMiddleware,
//	    authMiddleware,
//	)
//	handler := chain.Then(businessHandler)
//	resp, err := handler.Handle(ctx, req)
package middleware
