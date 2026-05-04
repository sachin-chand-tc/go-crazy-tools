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

package middleware_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sachin-chand-tc/go-crazy-tools/pkg/middleware"
)

// echoHandler returns the request string as-is.
var echoHandler = middleware.HandlerFunc[string, string](func(_ context.Context, req string) (string, error) {
	return req, nil
})

func TestHandlerFunc_Handle(t *testing.T) {
	t.Parallel()

	resp, err := echoHandler.Handle(context.Background(), "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp != "hello" {
		t.Fatalf("got %q, want %q", resp, "hello")
	}
}

func TestChain_EmptyChain(t *testing.T) {
	t.Parallel()

	chain := middleware.NewChain[string, string]()
	h := chain.Then(echoHandler)

	resp, err := h.Handle(context.Background(), "world")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp != "world" {
		t.Fatalf("got %q, want %q", resp, "world")
	}
}

func TestChain_OrderOfExecution(t *testing.T) {
	t.Parallel()

	var order []string

	makeMiddleware := func(label string) middleware.Middleware[string, string] {
		return func(next middleware.Handler[string, string]) middleware.Handler[string, string] {
			return middleware.HandlerFunc[string, string](func(ctx context.Context, req string) (string, error) {
				order = append(order, label+":before")
				resp, err := next.Handle(ctx, req)
				order = append(order, label+":after")
				return resp, err
			})
		}
	}

	chain := middleware.NewChain(makeMiddleware("A"), makeMiddleware("B"))
	h := chain.Then(echoHandler)
	_, _ = h.Handle(context.Background(), "x")

	want := []string{"A:before", "B:before", "B:after", "A:after"}
	if len(order) != len(want) {
		t.Fatalf("order length: got %d, want %d", len(order), len(want))
	}
	for i, v := range want {
		if order[i] != v {
			t.Errorf("order[%d]: got %q, want %q", i, order[i], v)
		}
	}
}

func TestChain_Append(t *testing.T) {
	t.Parallel()

	called := false
	mw := middleware.Middleware[string, string](func(next middleware.Handler[string, string]) middleware.Handler[string, string] {
		return middleware.HandlerFunc[string, string](func(ctx context.Context, req string) (string, error) {
			called = true
			return next.Handle(ctx, req)
		})
	})

	base := middleware.NewChain[string, string]()
	extended := base.Append(mw)
	h := extended.Then(echoHandler)
	_, _ = h.Handle(context.Background(), "test")

	if !called {
		t.Fatal("appended middleware was not called")
	}
}

func TestChain_ErrorPropagation(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("handler error")
	errHandler := middleware.HandlerFunc[string, string](func(_ context.Context, _ string) (string, error) {
		return "", sentinel
	})

	chain := middleware.NewChain[string, string]()
	h := chain.Then(errHandler)

	_, err := h.Handle(context.Background(), "x")
	if !errors.Is(err, sentinel) {
		t.Fatalf("error: got %v, want %v", err, sentinel)
	}
}
