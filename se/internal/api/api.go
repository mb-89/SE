// Package api is the registry of the calls one element offers another (the contracts that are not commands,
// such as C04 setting(...)). Chapter 7: empty, so every call answers ErrNotImplemented. Chapter 8 registers each
// element's calls.
package api

import (
	"encoding/json"
	"errors"
	"fmt"

	sio "se/internal/io"
)

// ErrNotImplemented is the stand-in answer of every call that no element has registered yet.
var ErrNotImplemented = errors.New("not implemented")

// Registry maps a call name ("E2.setting") to its function. A call gets the I/O modules of the caller: the real
// ones in `se`, the fakes in a test.
var Registry = map[string]func(x sio.IO, args json.RawMessage) (any, error){}

// Call runs a registered call, or answers ErrNotImplemented.
func Call(x sio.IO, name string, args json.RawMessage) (any, error) {
	f, ok := Registry[name]
	if !ok {
		return nil, fmt.Errorf("%s: %w", name, ErrNotImplemented)
	}
	return f(x, args)
}
