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

package errors

import (
	stderrors "errors"
	"fmt"
)

// Kind is a machine-readable tag that classifies an error by its semantic
// category. It is intended for use in HTTP handlers, gRPC interceptors, and
// observability pipelines that need to branch on error type without parsing
// message strings.
type Kind string

// Predefined error kinds. Use these constants when constructing errors so that
// consumer code can switch on them reliably.
const (
	// KindNotFound indicates that a requested resource does not exist.
	KindNotFound = Kind("not_found")

	// KindUnauthorized indicates a missing or invalid authentication credential.
	KindUnauthorized = Kind("unauthorized")

	// KindForbidden indicates that the caller is authenticated but lacks
	// permission to perform the requested operation.
	KindForbidden = Kind("forbidden")

	// KindInvalid indicates that the input is malformed or fails validation.
	KindInvalid = Kind("invalid")

	// KindConflict indicates a state conflict, e.g. a duplicate resource.
	KindConflict = Kind("conflict")

	// KindInternal indicates an unexpected internal error.
	KindInternal = Kind("internal")

	// KindUnavailable indicates that the service or dependency is temporarily
	// unavailable.
	KindUnavailable = Kind("unavailable")

	// KindTimeout indicates that an operation exceeded its deadline.
	KindTimeout = Kind("timeout")

	// KindUnknown is the default kind for errors whose category is not known.
	KindUnknown = Kind("unknown")
)

// Error is a structured error value that pairs a Kind with a human-readable
// message and an optional wrapped cause.
type Error struct {
	kind    Kind
	message string
	cause   error
}

// New creates a new Error with the given kind and message.
func New(kind Kind, message string) *Error {
	return &Error{kind: kind, message: message}
}

// Wrap creates a new Error that wraps cause, adding a kind and message.
// The wrapped cause is accessible via errors.Unwrap and errors.Is/As.
func Wrap(kind Kind, message string, cause error) *Error {
	return &Error{kind: kind, message: message, cause: cause}
}

// Wrapf creates a new Error with a formatted message, wrapping cause.
func Wrapf(kind Kind, cause error, format string, args ...any) *Error {
	return &Error{kind: kind, message: fmt.Sprintf(format, args...), cause: cause}
}

// Kind returns the semantic Kind of this error.
func (e *Error) Kind() Kind { return e.kind }

// Error implements the error interface.
func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %v", e.message, e.cause)
	}
	return e.message
}

// Unwrap returns the wrapped cause, or nil if there is none.
// This enables errors.Is and errors.As to traverse the error chain.
func (e *Error) Unwrap() error { return e.cause }

// Is reports whether target is an *Error with the same Kind.
// This is used by errors.Is for Kind-based matching.
func (e *Error) Is(target error) bool {
	var t *Error
	if stderrors.As(target, &t) {
		return e.kind == t.kind
	}
	return false
}

// IsKind reports whether err or any error in its chain has the given Kind.
func IsKind(err error, k Kind) bool {
	var e *Error
	if stderrors.As(err, &e) {
		return e.kind == k
	}
	return false
}

// KindOf returns the Kind of the first *Error in err's chain, or KindUnknown
// if no *Error is found.
func KindOf(err error) Kind {
	var e *Error
	if stderrors.As(err, &e) {
		return e.kind
	}
	return KindUnknown
}
