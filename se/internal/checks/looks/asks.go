package looks

import (
	"maps"
	"slices"
	"time"

	"se/internal/checks/finds"
	"se/internal/checks/trace"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/msg"
)

// Reply is what the owner of the findings answers about the trace alone.
type Reply struct {
	Due   int          `json:"due"`             // the files that the owner did not check yet: ask again
	Lost  string       `json:"lost,omitempty"`  // why the first look of the owner at the project failed, for an ask with looks
	Nodes []trace.Node `json:"nodes,omitempty"` // the trace of the project, for an ask with trace
	Looks []Look       `json:"looks,omitempty"` // its open looks, for an ask with looks
}

func (r Reply) due() int { return r.Due }

// RunName is the request for the findings of the named files, or of every file, as they are now (contracts.cue).
const RunName = "checks/run"

// TraceName is the value on the hub that holds the trace of the project.
const TraceName = "trace/current"

// stillFor is how long a command asks an owner that comes no further. One ask takes allWait, and a batch of files on a slow
// disk some seconds.
const stillFor = 20 * time.Second

// AskOwner asks the owner until it checked every file that the answer needs. Only the first ask takes in what changed: else
// an index that follows no file would make each changed file due again at each ask, and on a slow disk there would be no end.
// ok is false for an owner that comes no further: the caller then checks the files itself.
func AskOwner[R interface{ due() int }](x sio.IO, chat string, args map[string]any) (res R, ok bool) {
	args = maps.Clone(args)
	least, at := -1, time.Time{} // the fewest files that were due, and since when
	for {
		res, err := items.AskRecord[R](x.Hub, cli.ModuleName, chat, RunName, args)
		due := res.due()
		if err != nil || due == 0 || args["trace"] != nil || args["looks"] != nil {
			return res, err == nil && due == 0
		}
		if now := x.Clock.Now(); least < 0 || due < least {
			least, at = due, now
		} else if now.Sub(at) >= stillFor {
			return res, false
		}
		args["more"] = true
	}
}

// The times of Begun: how long a command waits at most for the first look at a project, how long that look may fail before the
// command says so (a part that has just started may fail once), and the pause between two asks.
const (
	BegunMost  = 10 * time.Second
	begunLost  = 300 * time.Millisecond
	BegunPause = 20 * time.Millisecond
)

// Begun waits until the owner has looked at the whole project once since the hub started, and says whether it has. Else why
// says what to tell: the look failed, or it goes on. It comes back at once, with nothing to tell, in a project that nobody checks
// (checks.background off, or no project of SE).
func Begun(x sio.IO) (begun bool, why string) {
	if x.Hub == nil || x.Clock == nil {
		return false, ""
	}
	from := x.Clock.Now()
	var lost time.Time // since when each answer says that the look failed
	for ; ; x.Clock.Sleep(BegunPause) {
		res, err := items.AskRecord[Reply](x.Hub, cli.ModuleName, "", RunName, map[string]any{"looks": true})
		now := x.Clock.Now()
		switch {
		case err != nil || res.Due == 0:
			return err == nil, ""
		case res.Lost == "":
			lost = time.Time{}
		case lost.IsZero():
			lost = now
		case now.Sub(lost) >= begunLost:
			return false, "SE cannot check the project (" + res.Lost + "); remedy: se check --all"
		}
		if now.Sub(from) >= BegunMost {
			return false, "SE still checks the project; remedy: ask again in a moment"
		}
	}
}

// PublishTrace writes the trace on the hub: what each node rests on, the open looks as its suspects, as its orphans
// what nothing needs any more, and as bare the files that trace to nothing, as their open findings say. The status counts them (S).
func PublishTrace(x sio.IO, g *trace.Graph, open []Look) error {
	p, err := finds.PortOf(x)
	if p == nil || err != nil {
		return err
	}
	bare, err := finds.OpenAt(x, string(errid.TraceNothing))
	if err != nil {
		return err
	}
	tr := TraceOf(g, open)
	for _, f := range bare.Findings {
		tr.Bare = append(tr.Bare, f.Path)
	}
	slices.Sort(tr.Bare)
	tr.Bare = slices.Compact(tr.Bare)
	return p.Write(TraceName, tr)
}

// TraceOf gives the trace as it stands on the hub: what each node rests on, the open looks as its suspects, and what nothing
// needs any more as its orphans.
func TraceOf(g *trace.Graph, open []Look) *msg.Trace {
	tr := &msg.Trace{Type: "trace", V: msg.Version("trace"), Links: map[string][]string{}, Orphans: []string{},
		Suspects: map[string][]string{}, Clipped: append([]string{}, g.Clipped...)}
	for _, u := range trace.Leftovers(g) {
		tr.Orphans = append(tr.Orphans, u.Node.ID)
	}
	for i, n := range g.Nodes {
		for _, e := range g.Above[i] {
			tr.Links[n.ID] = append(tr.Links[n.ID], g.Nodes[e.To].ID)
		}
	}
	for _, l := range open {
		tr.Suspects[l.On.ID] = append(tr.Suspects[l.On.ID], l.At.ID)
	}
	return tr
}

// CodePath is the path of the one finding for all code of a project with no item.
const CodePath = "the code"
