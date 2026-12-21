package work

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The contract tests of push/package for its responder, the instance work (WQ4.2). The scripted calls are those of
// the examples in examples.cue: the Git calls go through vc/read and vc/write, the verdict through checks/verdict.

func raw(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

type obj = map[string]any

func call(name string, args obj, reply any) fakehub.Call {
	return fakehub.Call{Name: name, Ask: raw(obj{"args": args}), Reply: raw(reply)}
}

func head(ref, id string) fakehub.Call {
	return call("vc/read", obj{"op": "head", "ref": ref}, obj{"answer": obj{"type": "item", "v": 1,
		"path": "git:head " + ref, "template": "vc/head", "hash": "a1b2c3d4e5f6", "body": "",
		"fields": obj{"head": obj{"id": id, "date": "2026-12-20T10:00:00Z", "author": "worker", "message": "work"}}}})
}

func logOf(ids ...string) fakehub.Call {
	var log []obj
	for _, id := range ids {
		log = append(log, obj{"id": id, "date": "2026-12-20T10:00:00Z", "author": "worker", "message": "work",
			"files": []string{}})
	}
	return call("vc/read", obj{"op": "log", "ref": "HEAD"}, obj{"answer": obj{"type": "item", "v": 1,
		"path": "git:log HEAD", "template": "vc/log", "hash": "a1b2c3d4e5f6", "body": "", "fields": obj{"log": log}}})
}

func done(args obj, text string) fakehub.Call {
	return call("vc/write", args, obj{"answer": obj{"type": "answer", "v": 1, "text": text, "needs_person": false}})
}

func verdict(tree string, allow bool, cause string) fakehub.Call {
	return call("checks/verdict", obj{"tree": tree, "target": "dev"}, obj{"answer": obj{"type": "verdict", "v": 1,
		"allow": allow, "cause": cause, "expectation": "every link names an item", "remedy": "fix the link", "reason": "the checks said"}})
}

const (
	pkgRef  = "refs/remotes/origin/work/WP-12"
	baseRef = "refs/remotes/origin/main"
)

// onPackage is the start of every push: HEAD is the tip of work/WP-12, then the fetch of the base and the package
// branch, which the remote holds at tip.
func onPackage(tip string) []fakehub.Call {
	return []fakehub.Call{head("work/WP-12", "c0aa11"), head("HEAD", "c0aa11"),
		done(obj{"op": "fetch", "branch": "main"}, ""), done(obj{"op": "fetch", "branch": "work/WP-12"}, ""),
		head(pkgRef, tip)}
}

// merged is one try that finds the package branch of the remote in HEAD and merges the base: one merge.
func merged(tip, mergeID string) []fakehub.Call {
	return []fakehub.Call{head(pkgRef, tip), logOf(tip), head(baseRef, "b1b1b1"), logOf(tip),
		done(obj{"op": "merge", "branch": baseRef, "into": "work/WP-12"}, mergeID), head("HEAD", mergeID)}
}

func pusher(t *testing.T, calls ...fakehub.Call) *fakehub.Hub {
	t.Helper()
	h := fakehub.New(t, "work")
	h.GivenMessages("session/events", &msg.Session{Type: "session", V: 1, Event: "start", Session: "w-12",
		Role: "worker", Package: "WP-12", Harness: "claude-code"})
	h.Script(calls...)
	return h
}

func pushAsk(session string) *msg.Request {
	return &msg.Request{Type: "request", V: 1, Kind: "push/package", Args: obj{}, Actor: "agent", Session: session}
}

// askPush asks push/package as the agent and gives the verdict.
func askPush(t *testing.T, h *fakehub.Hub, ask *msg.Request) *msg.Verdict {
	t.Helper()
	m := &Module{Port: h.Port()}
	stop, err := m.ServePush()
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	got, err := h.AskAs("agent", "push/package", ask)
	if err != nil || len(got) != 1 {
		t.Fatalf("push/package: %v, %v", got, err)
	}
	v, ok := got[0].(*msg.Verdict)
	if !ok || kit.Check(t, v) != nil {
		t.Fatalf("push/package gave %#v", got[0])
	}
	h.Done()
	return v
}

// Example "the agent pushes WP-12".
//
// Contract: CT.work.push/package.1
func TestContractThePackagePushes(t *testing.T) {
	calls := append(onPackage("c0aa11"), merged("c0aa11", "4f2a1c")...)
	calls = append(calls, verdict("4f2a1c", true, ""),
		done(obj{"op": "push", "branch": "work/WP-12", "expect": "c0aa11"}, ""))
	v := askPush(t, pusher(t, calls...), pushAsk("w-12"))
	if !v.Allow || !strings.Contains(v.Reason, "pushed WP-12 to work/WP-12 at 4f2a1c") {
		t.Fatalf("verdict %+v", v)
	}
}

// Error case "the package branch moved": the first push finds the remote moved; the second try merges the other
// worker's commit, asks the verdict again and pushes with the new lease.
//
// Contract: CT.work.push/package.2
func TestContractThePackageBranchMoved(t *testing.T) {
	calls := append(onPackage("c0aa11"), merged("c0aa11", "4f2a1c")...)
	calls = append(calls, verdict("4f2a1c", true, ""), call("vc/write",
		obj{"op": "push", "branch": "work/WP-12", "expect": "c0aa11"}, obj{"refused": obj{"cause": "the remote moved",
			"expectation": "work/WP-12 is at c0aa11 on origin", "remedy": "fetch, merge, retest",
			"detail": obj{"remote": "origin", "branch": "work/WP-12", "now": "7b3e90"}}}),
		done(obj{"op": "fetch", "branch": "main"}, ""), done(obj{"op": "fetch", "branch": "work/WP-12"}, ""),
		head(pkgRef, "7b3e90"), head(pkgRef, "7b3e90"), logOf("4f2a1c", "c0aa11"),
		done(obj{"op": "merge", "branch": pkgRef, "into": "work/WP-12"}, "5c1d22"),
		head(baseRef, "b1b1b1"), logOf("5c1d22", "b1b1b1"), head("HEAD", "5c1d22"), verdict("5c1d22", true, ""),
		done(obj{"op": "push", "branch": "work/WP-12", "expect": "7b3e90"}, ""))
	v := askPush(t, pusher(t, calls...), pushAsk("w-12"))
	if !v.Allow || !strings.Contains(v.Reason, "at 5c1d22") {
		t.Fatalf("verdict %+v", v)
	}
}

// Error case "an open error finding" (P-T3): the verdict refuses, no push call is made, the finding is named.
//
// Contract: CT.work.push/package.3
func TestContractAnOpenErrorFinding(t *testing.T) {
	calls := append(onPackage("c0aa11"), merged("c0aa11", "4f2a1c")...)
	calls = append(calls, verdict("4f2a1c", false, "link [[F99]] names no item"))
	v := askPush(t, pusher(t, calls...), pushAsk("w-12"))
	if v.Allow || !strings.Contains(v.Cause, "F99") {
		t.Fatalf("verdict %+v", v)
	}
}

// P-T4 at the door: a conflict of the merge is named, and nothing is pushed.
func TestPushConflictNamesPaths(t *testing.T) {
	calls := append(onPackage("c0aa11"), head(pkgRef, "c0aa11"), logOf("c0aa11"), head(baseRef, "b1b1b1"),
		logOf("c0aa11"), call("vc/write", obj{"op": "merge", "branch": baseRef, "into": "work/WP-12"},
			obj{"refused": obj{"cause": "the merge conflicts", "expectation": "a merge with no conflict",
				"remedy": "solve", "detail": obj{"conflicts": []string{"a.txt", "dir/b.txt"}}}}))
	v := askPush(t, pusher(t, calls...), pushAsk("w-12"))
	if v.Allow || !strings.Contains(v.Cause, "a.txt, dir/b.txt") {
		t.Fatalf("verdict %+v", v)
	}
}

// P-T7 at the door: HEAD is not the tip of work/WP-12, so the push is refused before a fetch or a merge.
func TestPushFromAnotherBranchIsRefused(t *testing.T) {
	v := askPush(t, pusher(t, head("work/WP-12", "c0aa11"), head("HEAD", "dddd22")), pushAsk("w-12"))
	if v.Allow || !strings.Contains(v.Cause, "not on work/WP-12") {
		t.Fatalf("verdict %+v", v)
	}
}

// A session with no package is refused and nothing is called.
func TestPushWithoutPackageIsRefused(t *testing.T) {
	h := pusher(t)
	m := &Module{Port: h.Port()}
	stop, err := m.ServePush()
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	_, err = h.AskAs("agent", "push/package", pushAsk("s-41"))
	if r := kit.Refused(t, err); !strings.Contains(r.Cause, "s-41") {
		t.Fatalf("refusal %+v", r)
	}
	if len(h.Made()) != 0 {
		t.Fatalf("calls made: %v", h.Made())
	}
}

// An ask with an arg is outside assume.
func TestPushTakesNoArgs(t *testing.T) {
	h := pusher(t)
	m := &Module{Port: h.Port()}
	stop, err := m.ServePush()
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	ask := pushAsk("w-12")
	ask.Args = obj{"force": "yes"}
	_, err = h.AskAs("agent", "push/package", ask)
	kit.Refused(t, err)
}
