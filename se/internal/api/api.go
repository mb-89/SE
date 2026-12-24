// Package api is the registry of the calls one element offers another (the contracts that are not commands,
// such as C04 setting(...)), and the values that cross between elements. Chapter 8 registers each element's calls.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ErrNotImplemented is the stand-in answer of every call that no element has registered yet.
var ErrNotImplemented = errors.New("not implemented")

// Call runs the call name that x offers (sio.IO), or answers ErrNotImplemented.
func Call(x interface {
	Offer(name string) func(args json.RawMessage) (any, error)
}, name string, args json.RawMessage) (any, error) {
	f := x.Offer(name)
	if f == nil {
		return nil, fmt.Errorf("%s: %w", name, ErrNotImplemented)
	}
	return f(args)
}

// Finding is one finding (C05): rule, path, line, severity (info, warning, error or critical: F10), cause and
// remedy. A read gives the findings it met as values; the command reports them (E6). A finding with no severity
// closes the open findings of its rule on its path (C05 resolve_finding).
type Finding struct {
	Rule     string `json:"rule"`
	Path     string `json:"path"`
	Line     int    `json:"line,omitempty"`
	Severity string `json:"severity"`
	Cause    string `json:"cause"`
	Remedy   string `json:"remedy"`
}

// Closed is the finding that closes the open findings of the rule on the path p.
func Closed(rule, p string) Finding { return Finding{Rule: rule, Path: p} }
