package checks

import (
	"slices"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/process/guards/line"
	"se/internal/state"
)

// CallName is the request of the guard for what the checks know of a tool call that it judges (contracts.cue).
const CallName = "checks/call"

// ByHand is what se test knows of a test command that runs by hand: why it is the way here, and the line of se test that does
// the same in the folder dir.
type ByHand interface {
	Why(match string) string
	Line(dir string, words []string) string
}

// Call answers CallName in the project of x.
func Call(x sio.IO, tests ByHand) func(ask msg.Message) ([]msg.Message, error) {
	return func(ask msg.Message) ([]msg.Message, error) {
		r, ok := ask.(*msg.Request)
		if !ok {
			return nil, msg.Refuse(errid.MsgType, CallName+" got a "+msg.NameOf(ask)+" message", "a request", "send a request on "+CallName)
		}
		text := func(k string) string { s, _ := r.Args[k].(string); return s }
		out := map[string]any{}
		switch {
		case r.Args["commit"] == true:
			es, err := commit(x, line.Reading{Adds: namesOf(r.Args["adds"]), Updates: namesOf(r.Args["updates"])})
			if err != nil {
				return nil, err
			}
			out["entries"] = es
		case text("document") != "":
			f := x.Files
			if top := text("top"); top != "" {
				f = files.Real{Root: top}
			}
			out["patched"] = Patched(f, text("document"))
		case r.Args["flow"] == true:
			out["flow"] = state.Flow(x.VCS)
		case text("match") != "":
			out["why"] = tests.Why(text("match"))
		default:
			out["line"] = tests.Line(text("folder"), namesOf(r.Args["words"]))
		}
		return []msg.Message{&msg.Item{Type: "item", V: 1, Path: CallName, Hash: "0", Fields: out}}, nil
	}
}

// namesOf gives a list of texts of an ask.
func namesOf(v any) []string {
	l, _ := v.([]any)
	out, _ := v.([]string)
	for _, a := range l {
		if s, ok := a.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// commit gives what the git commit of the shell line rd may not take, as entries of the guard: a handover, a retro, and a file that
// SE derived.
func commit(x sio.IO, rd line.Reading) ([]any, error) {
	untracked, changed, err := x.VCS.Uncommitted()
	if err != nil {
		return nil, err
	}
	out := []any{}
	add := func(rule, cause, remedy string) {
		out = append(out, map[string]any{"rule": rule, "cause": cause, "remedy": remedy})
	}
	// what the commit can take: a file that Git does not track only when the line adds it; the others are staged or known
	all := slices.Concat(slices.DeleteFunc(slices.Clone(untracked), func(p string) bool { return !line.Takes(rd.Adds, p) }), changed)
	if ps, err := Handovers(x, all, "HEAD"); err == nil && len(ps) > 0 {
		cause, _ := HandoverRefusal(ps)
		add(GuardHandover, cause, "")
	}
	if ps, err := Retros(x, all, "HEAD"); err == nil && len(ps) > 0 {
		cause, _ := RetroRefusal(ps)
		add(GuardRetro, cause, "")
	}
	if cause, remedy, _ := Views(x, untracked, changed, rd); cause != "" { // Git that does not answer stops the commit itself
		add(guardHome, cause, remedy)
	}
	return out, nil
}
