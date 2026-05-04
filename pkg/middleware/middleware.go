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

package middleware

import "context"

// Handler processes a request of type Req and returns a response of type Resp.
// Implementations must honour context cancellation and deadlines.
type Handler[Req, Resp any] interface {
	Handle(ctx context.Context, req Req) (Resp, error)
}

// HandlerFunc is a function that implements Handler.
// It allows ordinary functions to be used as handlers without defining a
// new named type.
type HandlerFunc[Req, Resp any] func(ctx context.Context, req Req) (Resp, error)

// Handle implements Handler by calling f.
func (f HandlerFunc[Req, Resp]) Handle(ctx context.Context, req Req) (Resp, error) {
	return f(ctx, req)
}

// Middleware wraps a Handler and returns a new Handler.
// It is the fundamental building block of the chain.
type Middleware[Req, Resp any] func(Handler[Req, Resp]) Handler[Req, Resp]

// Chain is an ordered sequence of Middleware that wraps a final Handler.
// The zero value is a no-op chain that passes requests directly to the
// final handler.
type Chain[Req, Resp any] struct {
	middlewares []Middleware[Req, Resp]
}

// NewChain returns a Chain that applies the given middleware in order.
// The first middleware in the list is the outermost wrapper (it runs first
// on the request and last on the response).
func NewChain[Req, Resp any](mws ...Middleware[Req, Resp]) Chain[Req, Resp] {
	return Chain[Req, Resp]{middlewares: append([]Middleware[Req, Resp]{}, mws...)}
}

// Append returns a new Chain with the given middleware appended to the end of
// the existing chain. The original Chain is not modified.
func (c Chain[Req, Resp]) Append(mws ...Middleware[Req, Resp]) Chain[Req, Resp] {
	merged := make([]Middleware[Req, Resp], len(c.middlewares)+len(mws))
	copy(merged, c.middlewares)
	copy(merged[len(c.middlewares):], mws)
	return Chain[Req, Resp]{middlewares: merged}
}

// Then wraps final with all middleware in the chain and returns the resulting
// Handler. Calls to Handle on the returned handler will traverse the
// middleware in order before reaching final.
func (c Chain[Req, Resp]) Then(final Handler[Req, Resp]) Handler[Req, Resp] {
	h := final
	// Wrap in reverse so that the first middleware in the slice is outermost.
	for i := len(c.middlewares) - 1; i >= 0; i-- {
		h = c.middlewares[i](h)
	}
	return h
}
