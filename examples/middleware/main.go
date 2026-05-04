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

// Command middleware demonstrates the generic middleware chain in
// go-crazy-tools.
//
// It shows how to:
//   - define a Handler[Req, Resp] for a custom request/response pair
//   - write Middleware that wraps a Handler
//   - compose multiple middleware into a Chain
//   - call Chain.Then to produce the final wrapped Handler
package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/sachin-chand-tc/go-crazy-tools/pkg/middleware"
)

// ── Domain types ──────────────────────────────────────────────────────────────

type Request struct {
	Body string
}

type Response struct {
	Body string
}

// ── Business handler ──────────────────────────────────────────────────────────

// upperHandler is the core business logic: it upper-cases the request body.
var upperHandler = middleware.HandlerFunc[Request, Response](
	func(_ context.Context, req Request) (Response, error) {
		return Response{Body: strings.ToUpper(req.Body)}, nil
	},
)

// ── Middleware ────────────────────────────────────────────────────────────────

// loggingMiddleware logs the request and response bodies.
func loggingMiddleware(next middleware.Handler[Request, Response]) middleware.Handler[Request, Response] {
	return middleware.HandlerFunc[Request, Response](func(ctx context.Context, req Request) (Response, error) {
		fmt.Printf("[LOG] request  body: %q\n", req.Body)
		resp, err := next.Handle(ctx, req)
		if err == nil {
			fmt.Printf("[LOG] response body: %q\n", resp.Body)
		}
		return resp, err
	})
}

// timingMiddleware measures elapsed time.
func timingMiddleware(next middleware.Handler[Request, Response]) middleware.Handler[Request, Response] {
	return middleware.HandlerFunc[Request, Response](func(ctx context.Context, req Request) (Response, error) {
		start := time.Now()
		resp, err := next.Handle(ctx, req)
		fmt.Printf("[TIMING] elapsed: %v\n", time.Since(start))
		return resp, err
	})
}

// ── Main ──────────────────────────────────────────────────────────────────────

func main() {
	chain := middleware.NewChain(
		loggingMiddleware,
		timingMiddleware,
	)

	handler := chain.Then(upperHandler)

	resp, err := handler.Handle(context.Background(), Request{Body: "hello, go-crazy-tools!"})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Final response:", resp.Body)
}
