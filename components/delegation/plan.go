package delegation

import (
	"sort"
	"strings"
)

// A plan is a command's GitHub steps where gh is not usable, printed for the session to run with its
// GitHub tools (work_tickets.py Plan): each step's tool and its arguments, what to watch for and what
// it gives the steps after it, then what follows.

// Step is one GitHub step: the host's tool with its arguments, a note and what it gives.
type Step struct {
	Tool      string
	Arguments *Obj
	Note      string
	Gives     []string
}

// Plan is a command's GitHub steps in order, and what follows them.
type Plan struct {
	Title string
	Steps []Step
	Then  string
}

// sorted is v with every object's keys sorted, as json.dumps(sort_keys=True) writes it.
func sorted(v any) any {
	switch v := v.(type) {
	case *Obj:
		keys := v.Keys()
		sort.Strings(keys)
		o := O()
		for _, k := range keys {
			o.Set(k, sorted(v.Get(k)))
		}
		return o
	case []any:
		list := make([]any, len(v))
		for i, x := range v {
			list[i] = sorted(x)
		}
		return list
	}
	return v
}

// Text is the plan as the command prints it.
func (p Plan) Text() string {
	lines := []string{"GitHub plan: " + p.Title}
	for i, s := range p.Steps {
		lines = append(lines, itoa(i+1)+". "+s.Tool+" "+Dumps(sorted(s.Arguments), false))
		if s.Note != "" {
			lines = append(lines, "   "+s.Note)
		}
		if len(s.Gives) > 0 {
			lines = append(lines, "   Gives: "+strings.Join(s.Gives, ", "))
		}
	}
	if p.Then != "" {
		lines = append(lines, "Then: "+p.Then)
	}
	return strings.Join(lines, "\n")
}

// ownerRepo are the tools' owner and repo arguments for r.
func ownerRepo(r Repo) *Obj { return O("owner", r.Owner(), "repo", r.Name()) }

// with is o with the pairs set after its own keys.
func with(o *Obj, pairs ...any) *Obj {
	out := O()
	for _, k := range o.Keys() {
		out.Set(k, o.Get(k))
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		out.Set(pairs[i].(string), pairs[i+1])
	}
	return out
}

// labelStep is the plan step that adds or removes a label.
func labelStep(r Repo, number int, label string, add bool) Step {
	change := "without"
	if add {
		change = "with"
	}
	return Step{Tool: "issue_write", Arguments: with(ownerRepo(r), "method", "update", "issue_number", number,
		"labels", "<the issue's labels "+change+" "+label+">"),
		Note: "issue_read get_labels reads the issue's labels; issue_write sets the whole list"}
}
