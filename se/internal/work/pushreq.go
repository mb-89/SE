package work

import (
	"errors"
	"fmt"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/work/push"
)

// PushName is the request the Work module answers for the agent's push (WQ4.2).
const PushName = "push/package"

// The remote and the base branch of a push when the module names none: vc/write fetches and pushes origin.
const (
	pushRemote  = "origin"
	defaultBase = "main"
)

// HubPush is push.Git over the hub (WQ4.2 P7): reads through vc/read, writes through vc/write.
type HubPush struct{ Port sio.HubPort }

// OnBranch says whether HEAD is the tip of the local branch: vc/read has no op for the checked out branch, so the
// worker is on the package branch when HEAD is at its tip. A branch at the same tip holds the same tree.
func (h HubPush) OnBranch(branch string) (bool, error) {
	g := HubGit{h.Port}
	tip, err := g.Head(branch)
	var r *msg.Refusal
	if errors.As(err, &r) && r.ID == "vc.ref.unknown" {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	head, err := g.Head("HEAD")
	if err != nil {
		return false, err
	}
	return head.ID == tip.ID, nil
}

// Head gives the newest commit of ref; a ref with no commit gives sio.ErrNotFound.
func (h HubPush) Head(ref string) (sio.Commit, error) {
	c, err := HubGit{h.Port}.Head(ref)
	var r *msg.Refusal
	if errors.As(err, &r) && r.ID == "vc.ref.unknown" {
		return c, sio.ErrNotFound
	}
	return c, err
}

// Log gives the commits of ref and its ancestors.
func (h HubPush) Log(ref string) ([]sio.Commit, error) { return HubGit{h.Port}.Log(ref) }

func (h HubPush) write(args map[string]any) error {
	_, err := h.Port.Call("vc/write", &msg.Request{Kind: "vc/write", Args: args, Actor: "agent"})
	return err
}

// Fetch brings one branch of the remote; vc/write fetches origin. A branch the remote lacks gives sio.ErrNotFound.
func (h HubPush) Fetch(_, branch string) error {
	err := h.write(map[string]any{"op": "fetch", "branch": branch})
	var r *msg.Refusal
	if errors.As(err, &r) && strings.Contains(r.Cause, sio.ErrNotFound.Error()) {
		return fmt.Errorf("%s: %w", branch, sio.ErrNotFound)
	}
	return err
}

// Merge merges ref into the branch into; a conflict is a refusal that names the paths, and nothing changed.
func (h HubPush) Merge(into, ref, message string) ([]string, error) {
	err := h.write(map[string]any{"op": "merge", "branch": ref, "into": into, "message": message})
	var r *msg.Refusal
	if !errors.As(err, &r) {
		return nil, err
	}
	switch c := r.Detail["conflicts"].(type) {
	case []string:
		return c, nil
	case []any:
		out := make([]string, len(c))
		for i, p := range c {
			out[i], _ = p.(string)
		}
		return out, nil
	}
	return nil, err
}

// PushWithLease pushes branch with expect, the id last seen on the remote. A moved remote gives *sio.Moved.
func (h HubPush) PushWithLease(remote, branch, expect string) error {
	err := h.write(map[string]any{"op": "push", "branch": branch, "expect": expect})
	var r *msg.Refusal
	if errors.As(err, &r) && r.Cause == "the remote moved" {
		now, _ := r.Detail["now"].(string)
		return &sio.Moved{Remote: remote, Branch: branch, Now: now}
	}
	return err
}

// HubChecks is push.Checks over checks/verdict.
type HubChecks struct{ Port sio.HubPort }

// Verdict asks checks/verdict for the committed tree.
func (h HubChecks) Verdict(tree, target string) (msg.Verdict, error) {
	ms, err := h.Port.Call("checks/verdict", &msg.Request{Kind: "checks/verdict", Actor: "agent",
		Args: map[string]any{"tree": tree, "target": target}})
	if err != nil {
		return msg.Verdict{}, err
	}
	if len(ms) == 1 {
		if v, ok := ms[0].(*msg.Verdict); ok {
			return *v, nil
		}
	}
	return msg.Verdict{}, fmt.Errorf("checks/verdict gave %d messages, want one verdict", len(ms))
}

// ServePush answers push/package on the port until stop.
func (m *Module) ServePush() (stop func(), err error) { return m.Port.Answer(PushName, m.AskPush) }

// AskPush answers one ask of push/package: it finds the package of the asking session in session/events and hands
// it in with push.Package. An ask outside assume (args: {}) or from a session with no package is refused.
func (m *Module) AskPush(ask msg.Message) ([]msg.Message, error) {
	req, ok := ask.(*msg.Request)
	if !ok || req.Kind != PushName {
		return nil, &msg.Refusal{Cause: "the ask is not a request of push/package",
			Expectation: "the Work queue answers push/package here", Remedy: "ask the element that answers it"}
	}
	for k := range req.Args {
		return nil, &msg.Refusal{Cause: "push/package takes no arg " + k,
			Expectation: "the contract of push/package takes no args", Remedy: "leave out " + k}
	}
	pkg := m.packageOf(req.Session)
	if pkg == "" {
		return nil, &msg.Refusal{Cause: "session " + req.Session + " holds no package",
			Expectation: "a push comes from a worker session that claimed a package",
			Remedy:      "claim a package first, then push from its session"}
	}
	base := cmpBase(m.Base)
	v, err := push.Package(HubPush{m.Port}, HubChecks{m.Port}, push.Request{Package: pkg, Remote: pushRemote, Base: base})
	if err != nil {
		return nil, err
	}
	v.V = msg.Version("verdict")
	return []msg.Message{&v}, nil
}

func cmpBase(b string) string {
	if b == "" {
		return defaultBase
	}
	return b
}

// packageOf gives the package of the newest start event of the session, "" when it has none.
func (m *Module) packageOf(session string) string {
	v, err := m.Port.Read("session/events")
	if err != nil || !v.Provided {
		return ""
	}
	pkg := ""
	for _, x := range v.Messages {
		if s, ok := x.(*msg.Session); ok && s.Session == session && s.Event == "start" && s.Package != "" {
			pkg = s.Package
		}
	}
	return pkg
}
