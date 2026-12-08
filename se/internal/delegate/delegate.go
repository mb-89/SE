// Package delegate is E5 Delegation.
package delegate

import (
	"encoding/json"
	"fmt"
	"strconv"

	"se/internal/api"
	sio "se/internal/io"
)

// Settings are the settings E5 reads, with their defaults (C04): the worker cap (C3).
var Settings = map[string]any{"work.max_workers": 1}

// NeedDepth is the subagent spawn depth SE needs: SE agent, integrator, worker (A12).
const NeedDepth = 3

// depthVar is the Claude Code setting of the spawn depth.
const depthVar = "CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH"

func init() { api.Registry["E5.delegate"] = delegateCall }

// Order is a work order (C20).
type Order struct {
	Step     string   `json:"step"`
	Element  string   `json:"element"`
	Reads    []string `json:"reads"`
	Writes   []string `json:"writes"`
	DoneWhen string   `json:"done_when"`
}

// Depth checks the spawn depth before a start: an error when the environment sets it lower than SE needs.
func Depth(env map[string]string) error {
	v, ok := env[depthVar]
	if !ok {
		return nil
	}
	if d, err := strconv.Atoi(v); err != nil || d < NeedDepth {
		return fmt.Errorf("subagent depth is %s; SE needs %d (%s)", v, NeedDepth, depthVar)
	}
	return nil
}

// Delegate starts a worker for the order (C20). Only the depth check is built.
func Delegate(x sio.IO, o Order) (any, error) {
	if err := Depth(x.Env); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("E5.delegate: %w", api.ErrNotImplemented)
}

func delegateCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Order Order }
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("delegate needs an order: %w", err)
	}
	return Delegate(x, a.Order)
}
