package delegation

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// The gate: the steps whose owner's Go port is still missing, which the commands ask SE's Python
// for through `work_tickets.py filing-gate <step>` (its request's JSON on stdin, its answer's on
// stdout). For the issues commands' filings: the template gate (body, check, stamp, unhold, routed),
// which the Go template engine's cut-over takes over, and the filing check and a finding's outcome
// (due, outcome), which the port of retro.py takes over. For the starts: the checkout's sync (sync),
// the field report check of the delivered pull requests (delivered), and the fleet check's findings
// and plan (fleet, fleet-plan), which the ports of the delivery group and the fleet check take over.
// Go asks Python only for these.

// Gate answers one step of a filing: its answer, or its refusal.
type Gate interface {
	Ask(ctx context.Context, step string, request *Obj) (*Obj, error)
}

// pythonGate is the Gate through SE's Python, run with uv as the start runs SE's scripts.
type pythonGate struct {
	root, se       string
	run            Process
	stdout, stderr io.Writer
}

func (g pythonGate) Ask(ctx context.Context, step string, request *Obj) (*Obj, error) {
	if g.se == "" {
		return nil, refuse("issues: SE's checkout is not known; pass --se <SE's checkout>")
	}
	argv := []string{"uv", "run", "--no-project", "--python", ">=3.11", "python",
		filepath.ToSlash(filepath.Join(g.se, "scripts", "work_tickets.py")), "filing-gate", "--worktree", g.root, step}
	out, errs, code, err := g.run(ctx, g.root, argv, Dumps(request, false))
	if err != nil {
		return nil, refuse("filing-gate %s could not run: %v", step, err)
	}
	return gateAnswer(step, out, errs, code, g.stdout, g.stderr)
}

// gateAnswer reads a gate step's run: what it printed goes to stdout, its warnings to stderr, and an
// `error: <reason>` on stderr is the step's refusal, word for word.
func gateAnswer(step, out, errs string, code int, stdout, stderr io.Writer) (*Obj, error) {
	warnings, reason, refused := errs, "", false
	if i := strings.Index(errs, "error: "); i >= 0 && (i == 0 || errs[i-1] == '\n') {
		warnings, reason, refused = errs[:i], strings.TrimSuffix(errs[i+len("error: "):], "\n"), true
	}
	fmt.Fprint(stderr, warnings)
	if code != 0 {
		if !refused {
			reason = fmt.Sprintf("work_tickets.py filing-gate %s failed with exit code %d: %s", step, code, strings.TrimSpace(errs))
		}
		return nil, &Refusal{reason}
	}
	v, err := Loads(out)
	answer, ok := v.(*Obj)
	if err != nil || !ok {
		return nil, refuse("work_tickets.py filing-gate %s answered no JSON object: %s", step, strings.TrimSpace(out))
	}
	fmt.Fprint(stdout, Str(answer.Get("printed")))
	return answer, nil
}

// gate is env's Gate, SE's Python where the env names none.
func (env Env) gate() Gate {
	if env.Gate != nil {
		return env.Gate
	}
	return pythonGate{root: env.Root, se: env.SE, run: Program, stdout: env.Stdout, stderr: env.Stderr}
}
