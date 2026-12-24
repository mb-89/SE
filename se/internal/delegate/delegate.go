// Package delegate is E5 Delegation.
package delegate

import (
	"encoding/json"
	"fmt"

	"se/internal/api"
	sio "se/internal/io"
)

// NeedDepth is the subagent spawn depth SE needs: SE agent, integrator, worker (A12).
const NeedDepth = 3

// Order is a work order (C20).
type Order struct {
	Step     string   `json:"step"`
	Element  string   `json:"element"`
	Reads    []string `json:"reads"`
	Writes   []string `json:"writes"`
	DoneWhen string   `json:"done_when"`
}

// Delegate starts a worker for the order (C20). Only the check before it is built: an error when the harness gives a lower
// spawn depth than SE needs (C39).
func Delegate(x sio.IO, o Order) (any, error) {
	if d, setting := x.Harness.SpawnDepth(x.Env); d < NeedDepth {
		return nil, fmt.Errorf("subagent depth is %d; SE needs %d (%s)", d, NeedDepth, setting)
	}
	return nil, fmt.Errorf("E5.delegate: %w", api.ErrNotImplemented)
}

// DelegateCall is the call E5.delegate {order} (C20).
func DelegateCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Order Order }
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("delegate needs an order: %w", err)
	}
	return Delegate(x, a.Order)
}
