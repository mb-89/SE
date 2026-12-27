package runner

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
)

// exitKinds are the kinds of run whose exit code a case checks, 0 when its want names none.
var exitKinds = []string{"cli", "prompt", "hook", "suite"}

// DefaultExit says whether the case relies on the default exit 0.
func DefaultExit(c Case) bool {
	_, ok := c.Want["exit"]
	return !ok && slices.Contains(exitKinds, c.Kind)
}

// textsIn checks that each text is in s.
func textsIn(fails *[]string, what, s string, texts []string) {
	for _, x := range texts {
		if !strings.Contains(s, x) {
			*fails = append(*fails, fmt.Sprintf("%s lacks %q", what, x))
		}
	}
}

// remedies gives the texts that follow "remedy:" in the output, one per line that has it.
func remedies(out string) []string {
	var rs []string
	for _, l := range strings.Split(out, "\n") {
		if _, rest, ok := strings.Cut(l, "remedy:"); ok {
			rs = append(rs, strings.TrimSpace(rest))
		}
	}
	return rs
}

// Check gives what of the case's want does not hold, against the run's answer and the states before and after.
func Check(c Case, before, after *State, r Result) []string {
	var fails []string
	want := c.Want
	if DefaultExit(c) {
		want = map[string]any{"exit": float64(0)}
		for k, v := range c.Want {
			want[k] = v
		}
	}
	for k, v := range want {
		switch k {
		case "exit":
			if n, ok := v.(float64); !ok || int(n) != r.Exit {
				fails = append(fails, fmt.Sprintf("exit %d, want %v (stderr %q)", r.Exit, v, strings.TrimSpace(r.Stderr)))
			}
		case "stdout_contains", "stderr_contains", "stdout_not_contains", "stderr_not_contains", "transcript_contains":
			out := r.Stdout
			switch k {
			case "stderr_contains", "stderr_not_contains":
				out = r.Stderr
			case "transcript_contains":
				out = r.Transcript
			}
			for _, s := range Strs(v) {
				if strings.Contains(out, s) == strings.HasSuffix(k, "_not_contains") {
					fails = append(fails, fmt.Sprintf("%s %q", k, s))
				}
			}
		case "stdout_says": // each text in one of its wordings, split by " | ": the words are an agent's
			for _, s := range Strs(v) {
				if !slices.ContainsFunc(strings.Split(s, " | "), func(w string) bool { return strings.Contains(strings.ToLower(r.Stdout), w) }) {
					fails = append(fails, fmt.Sprintf("%s %q", k, s))
				}
			}
		case "within":
			if n, ok := v.(float64); !ok || r.Elapsed > time.Duration(n*float64(time.Second)) {
				fails = append(fails, fmt.Sprintf("took %s, want within %v s", r.Elapsed.Round(time.Millisecond), v))
			}
		case "counted_within":
			switch n, ok := v.(float64); {
			case r.Agent == nil:
				fails = append(fails, "no record of the agent run: its transcript was not found")
			case !ok || r.Agent.Counted() > time.Duration(n*float64(time.Second)):
				fails = append(fails, fmt.Sprintf("took %s without the %s of the model, want within %v s; the slowest: %s",
					r.Agent.Counted().Round(time.Millisecond), r.Agent.Model.Round(time.Millisecond), v, r.Agent.Slowest(3)))
			}
		case "guidance_only":
			if r.Agent == nil {
				fails = append(fails, "no record of the agent run: its transcript was not found")
				continue
			}
			for _, g := range r.Agent.Guidance(Strs(v)) {
				fails = append(fails, "the agent loaded guidance that the work does not need: "+g)
			}
		case "stdout_ends":
			if !strings.HasSuffix(strings.TrimRight(r.Stdout, "\n "), fmt.Sprint(v)) {
				fails = append(fails, fmt.Sprintf("stdout does not end with %q", v))
			}
		case "stdout_starts":
			if !strings.HasPrefix(strings.TrimLeft(r.Stdout, "\n"), fmt.Sprint(v)) {
				fails = append(fails, fmt.Sprintf("stdout does not start with %q (first line %q)", v, strings.SplitN(strings.TrimLeft(r.Stdout, "\n"), "\n", 2)[0]))
			}
		case "remedy":
			rs := remedies(r.Stderr + "\n" + r.Stdout)
			if !slices.ContainsFunc(rs, func(x string) bool { return strings.Contains(x, fmt.Sprint(v)) }) {
				fails = append(fails, fmt.Sprintf("no remedy %q after \"remedy:\" (remedies: %q)", v, rs))
			}
		case "files":
			m, _ := v.(map[string]any)
			for p, want := range m {
				text, ok := after.File(p)
				switch {
				case want == nil && ok:
					fails = append(fails, "file exists: "+p)
				case want == nil && after.Under(p):
					fails = append(fails, "the folder holds files: "+p)
				case want != nil && !ok:
					fails = append(fails, "no file: "+p)
				case want != nil:
					textsIn(&fails, "file "+p, text, Strs(want)) // a text, or a list: each text
				}
			}
		case "files_not_contains":
			// {"path": "text" or ["text", ...]}: the file holds none of the texts, or does not exist
			m, _ := v.(map[string]any)
			for p, not := range m {
				text, _ := after.File(p)
				for _, x := range Strs(not) {
					if strings.Contains(text, x) {
						fails = append(fails, fmt.Sprintf("file %s holds %q", p, x))
					}
				}
			}
		case "commit_files":
			// {"<ref>": ["path", ...]} or {"<ref>": {"path": true, "other": null, "third": "text"}}: the commit the
			// ref names holds (true, or listed) or does not hold (null) each file; a text (or a list): the file
			// there holds it
			m, _ := v.(map[string]any)
			for n, want := range m {
				got, ok := after.Find(n)
				if !ok {
					fails = append(fails, "no ref: "+n)
					continue
				}
				paths := map[string]any{}
				if pm, isMap := want.(map[string]any); isMap {
					paths = pm
				} else {
					for _, p := range Strs(want) {
						paths[p] = true
					}
				}
				for p, w := range paths {
					text, holds := got.Tree[p]
					switch {
					case w == nil && holds:
						fails = append(fails, fmt.Sprintf("the commit of %s holds %s", n, p))
					case w != nil && !holds:
						fails = append(fails, fmt.Sprintf("the commit of %s does not hold %s", n, p))
					case w != nil && w != true:
						textsIn(&fails, fmt.Sprintf("%s in the commit of %s", p, n), text, Strs(w))
					}
				}
			}
		case "stdout_empty", "stderr_empty":
			out := map[bool]string{true: r.Stdout, false: r.Stderr}[k == "stdout_empty"]
			if (strings.TrimSpace(out) == "") != (v == true) {
				fails = append(fails, fmt.Sprintf("%s %v: the stream is %q", k, v, out))
			}
		case "count":
			// {"stdout": {"text": n}, "stderr": {...}, "<path>": {...}}: the text is in the stream or file n times
			m, _ := v.(map[string]any)
			for where, texts := range m {
				in, ok := map[string]string{"stdout": r.Stdout, "stderr": r.Stderr}[where]
				if !ok {
					in, _ = after.File(where)
				}
				tm, _ := texts.(map[string]any)
				for x, n := range tm {
					if got := strings.Count(in, x); float64(got) != n {
						fails = append(fails, fmt.Sprintf("%s holds %q %d times, want %v", where, x, got, n))
					}
				}
			}
		case "git_log_contains":
			textsIn(&fails, "git log of HEAD", after.Refs["HEAD"].Log, Strs(v))
		case "refs":
			m, _ := v.(map[string]any)
			for n, want := range m {
				got, ok := after.Find(n)
				switch {
				case want == nil && ok:
					fails = append(fails, "ref exists: "+n)
				case want != nil && !ok:
					fails = append(fails, "no ref: "+n)
				case want != nil && want != true && !strings.Contains(got.Msg, fmt.Sprint(want)):
					fails = append(fails, fmt.Sprintf("the commit of %s lacks %q in its message (%q)", n, want, got.Msg))
				}
			}
		case "branch_log":
			m, _ := v.(map[string]any)
			for n, want := range m {
				got, ok := after.Find(n)
				if !ok {
					fails = append(fails, "no ref: "+n)
					continue
				}
				textsIn(&fails, "git log of "+n, got.Log, Strs(want))
			}
		case "tags":
			m, _ := v.(map[string]any)
			for n, want := range m {
				got, ok := after.Refs["refs/tags/"+n]
				switch {
				case want == nil && ok:
					fails = append(fails, "tag exists: "+n)
				case want != nil && !ok:
					fails = append(fails, "no tag: "+n)
				case want != nil && want != true:
					on, _ := want.(map[string]any)
					if b, set := on["at"]; set {
						if r, found := after.Find(fmt.Sprint(b)); !found || r.ID != got.ID {
							fails = append(fails, fmt.Sprintf("tag %s is not at the tip of %v", n, b))
						}
					}
					if rm, set := on["remote"]; set {
						if rt, found := after.RTags[fmt.Sprint(rm)+"/"+n]; !found || rt.ID != got.ID {
							fails = append(fails, fmt.Sprintf("the remote %v has no tag %s on the same commit", rm, n))
						}
					}
					if b, set := on["on"]; set {
						r, found := after.Find(fmt.Sprint(b))
						if !found || !r.IDs[got.ID] {
							fails = append(fails, fmt.Sprintf("tag %s is not in the history of %v", n, b))
						}
					}
					if b, set := on["not_on"]; set {
						if r, found := after.Find(fmt.Sprint(b)); found && r.IDs[got.ID] {
							fails = append(fails, fmt.Sprintf("tag %s is in the history of %v", n, b))
						}
					}
				}
			}
		case "remote":
			m, _ := v.(map[string]any)
			for n, want := range m {
				got, ok := after.Remote[n]
				switch {
				case want == nil && ok:
					fails = append(fails, "the remote has the branch: "+n)
				case want != nil && !ok:
					fails = append(fails, "the remote has no branch: "+n)
				case want != nil:
					textsIn(&fails, "the remote's log of "+n, got.Log, Strs(want))
				}
			}
		case "head":
			if after.Head != fmt.Sprint(v) {
				fails = append(fails, fmt.Sprintf("head %q, want %q", after.Head, v))
			}
		case "unchanged":
			var ok []string
			if v != true {
				ok = Strs(v)
			}
			for _, ch := range Changed(before, after) {
				if !Allowed(ch, ok) {
					fails = append(fails, "changed: "+ch)
				}
			}
		case "result":
			got, _ := json.Marshal(r.Value)
			if wl, ok := v.([]any); ok {
				// A list answer: the same items in the same order.
				var gl []any
				_ = json.Unmarshal(got, &gl)
				if fmt.Sprint(gl) != fmt.Sprint(wl) {
					fails = append(fails, fmt.Sprintf("result = %v, want %v", gl, wl))
				}
				if r.Err != nil {
					fails = append(fails, "error: "+r.Err.Error())
				}
				break
			}
			var gm map[string]any
			_ = json.Unmarshal(got, &gm)
			m, _ := v.(map[string]any)
			for f, want := range m {
				if fmt.Sprint(gm[f]) != fmt.Sprint(want) {
					fails = append(fails, fmt.Sprintf("result.%s = %v, want %v", f, gm[f], want))
				}
			}
			if r.Err != nil {
				fails = append(fails, "error: "+r.Err.Error())
			}
		case "error":
			if r.Err == nil || !strings.Contains(r.Err.Error(), fmt.Sprint(v)) {
				fails = append(fails, fmt.Sprintf("error %v, want %q", r.Err, v))
			}
		default:
			fails = append(fails, "unknown want key "+k)
		}
	}
	fails = append(fails, r.StepFails...)
	if len(c.Want) == 0 && c.Status != "judged" {
		fails = append(fails, "no want")
	}
	sort.Strings(fails)
	return fails
}

// Strs reads a text or a list of texts.
func Strs(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		var out []string
		for _, s := range x {
			out = append(out, fmt.Sprint(s))
		}
		return out
	}
	return nil
}
