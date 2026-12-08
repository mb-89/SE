// Package api is the registry of the calls one element offers another (the contracts that are not commands,
// such as C04 setting(...)). Chapter 7: empty, so every call answers ErrNotImplemented. Chapter 8 registers each
// element's calls.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ErrNotImplemented is the stand-in answer of every call that no element has registered yet.
var ErrNotImplemented = errors.New("not implemented")

// Registry maps a call name ("E2.setting") to its function.
var Registry = map[string]func(args json.RawMessage) (any, error){}

// Call runs a registered call, or answers ErrNotImplemented.
func Call(name string, args json.RawMessage) (any, error) {
	f, ok := Registry[name]
	if !ok {
		return nil, fmt.Errorf("%s: %w", name, ErrNotImplemented)
	}
	return f(args)
}
