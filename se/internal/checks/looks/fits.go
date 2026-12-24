package looks

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/checks/say"
	"se/internal/checks/trace"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/state"
)

// fitsUsage is how se fits is typed: a reason for each place that fits, and an issue for each place that does not.
const fitsUsage = `se fits <id> --why "<reason>" [<id> --why "<reason>"]... or se fits <id> --issue <number>; the person: se fits --yes [<id>...]`

// fitsPart is one part of se fits: the places that it names, and the reason or the issue that stands for them.
type fitsPart struct {
	names      []string
	why, issue string
}

// fitsArgs reads the places of se fits, each with the --why or the --issue that comes after it.
func fitsArgs(args []string) (parts []fitsPart, no *cli.Answer) {
	refuse := func(id errid.ID, cause, remedy string) ([]fitsPart, *cli.Answer) {
		a := cli.Refuse(id, cause, remedy)
		return nil, &a
	}
	var p fitsPart
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			p.names = append(p.names, strings.TrimSuffix(a, ","))
			continue
		}
		if a != "--why" && a != "--issue" {
			return refuse(errid.CliUsage, "unknown option "+a, fitsUsage)
		}
		if len(p.names) == 0 {
			return refuse(errid.CliUsage, "no place stands before "+a, fitsUsage)
		}
		value := ""
		if i++; i < len(args) {
			value = strings.Join(strings.Fields(args[i]), " ")
		}
		if a == "--why" {
			if value == "" {
				return refuse(errid.ChecksFitsNoReason, "no reason for "+strings.Join(p.names, ", "), fitsUsage)
			}
			p.why = value
		} else {
			n, err := strconv.Atoi(strings.TrimPrefix(value, "#"))
			if err != nil || n < 1 {
				return refuse(errid.CliUsage, fmt.Sprintf("%q is no number of an issue", value), "se fits "+quote.Word(p.names[0])+" --issue <number>")
			}
			p.issue = strconv.Itoa(n)
		}
		parts, p = append(parts, p), fitsPart{}
	}
	if len(p.names) > 0 {
		return refuse(errid.ChecksFitsNoReason, "no reason for "+strings.Join(p.names, ", "),
			"se fits "+quote.Word(p.names[0])+` --why "<reason>": why it still fits the text that changed`)
	}
	if len(parts) == 0 {
		return refuse(errid.CliUsage, "se fits names nothing", fitsUsage)
	}
	return parts, nil
}

// eachPlace is the command that gives each of the places its own reason.
func eachPlace(ids []string) string {
	out := "se fits"
	for i, id := range ids {
		if i == trace.ShownRows {
			return out + " ..."
		}
		out += " " + quote.Word(id) + ` --why "<reason>"`
	}
	return out
}

// Fits is `se fits <id> --why <reason>`: the word that a named item, code file or test still fits the changed text that it
// rests on. `--issue <number>` says that it does not, and that its new text waits in the issue. It closes the looks with one
// commit that has no file. An agent gives each place a reason of its own, and its word only prepares the answer: the look stays
// open until the person says yes (sayYes). A person can give one for several, and can name the
// changed item itself: its words changed, and not what they mean, so nothing that rests on it is open.
func Fits(x sio.IO, args []string) cli.Answer {
	if slices.Contains(args, yesOption) && state.Mode(x) == "SE" {
		return sayYes(x, slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == yesOption }))
	}
	parts, no := fitsArgs(args)
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE keeps no trace here", "")
	}
	if no != nil {
		return *no
	}
	open, err := Looks(x)
	if err != nil {
		return cli.Fail(errid.ChecksTraceUnread, "cannot read the open looks ("+err.Error()+")", fitsUsage)
	}
	by := x.Harness.Caller(x.Env).Said()
	var tr sio.Trailers
	var said, rows []string
	for _, p := range parts {
		if by == "agent" && p.why != "" && len(p.names) > 1 {
			return cli.Refuse(errid.ChecksFitsNoReason, fmt.Sprintf("one reason for %d places: %s", len(p.names), strings.Join(p.names, ", ")),
				"read each place and give each its own reason: "+eachPlace(p.names))
		}
		for _, n := range p.names {
			what, ts, no := p.close(n, open, by)
			if no != nil {
				return *no
			}
			tr, said = append(tr, ts...), append(said, what)
			if p.why != "" {
				what += ": " + p.why
			}
			rows = append(rows, rowMark+what)
		}
	}
	what := strings.Join(said, ", ")
	head := what
	if len(said) > 2 {
		head = fmt.Sprintf("%d places looked at", len(said))
	}
	return answered(x, open, what, head+"\n\n"+strings.Join(rows, "\n"), say.Once(tr), by, fitsUsage)
}

// answered commits what somebody, by, said of the looks open, and tells what in the answer, with what is open now. again is the remedy of a
// commit that fails.
func answered(x sio.IO, open []Look, what, message string, tr sio.Trailers, by, again string) cli.Answer {
	if _, err := x.VCS.CommitEmpty(message, append(tr, sio.Trailer{Key: SaidBy, Value: by})); err != nil {
		return cli.Fail(errid.VcGit, "cannot commit it ("+err.Error()+")", again)
	}
	g, left, err := looksIn(x)
	if err == nil {
		err = Publish(x, g, left) // the status counts them: a commit with no file wakes nobody
	}
	if err != nil {
		return cli.Fail(errid.ChecksTraceUnread, "cannot read the open looks ("+err.Error()+")", "se check --trace")
	}
	done := "prepared for the person"
	if by != "agent" {
		done = say.Counted(len(slices.DeleteFunc(slices.Clone(open), func(o Look) bool {
			return slices.ContainsFunc(left, func(l Look) bool { return l.At.ID == o.At.ID && l.On.ID == o.On.ID })
		})), "look closed", "looks closed")
	}
	return cli.Result(what + ": " + done + "; " + openLine(left)).Report(lookFindings(left, LookFound(open))...)
}

// yesOption is the option of se fits with which the person takes what an agent prepared.
const yesOption = "--yes"

// yesUsage is the command of the person for the place.
func yesUsage(id string) string { return "se fits " + yesOption + " " + quote.Word(id) }

// sayYes is `se fits --yes [<id>...]`: the person takes the answers that an agent prepared, of the named places or of all. Each
// keeps the reason of the agent. No agent can say it.
func sayYes(x sio.IO, names []string) cli.Answer {
	if by := state.Caller(x); by.Said() == "agent" {
		return cli.Refuse(errid.ProcessPersonOnly, "only the person says yes to a prepared look", "the person runs se fits "+yesOption+" in a terminal of their own; se check --trace lists what waits"+by.Below())
	}
	open, err := Looks(x)
	if err != nil {
		return cli.Fail(errid.ChecksTraceUnread, "cannot read the open looks ("+err.Error()+")", fitsUsage)
	}
	var tr sio.Trailers
	var rows, met []string
	for _, l := range preparedOf(open) {
		i := slices.IndexFunc(names, func(n string) bool { return n == l.At.ID || n == l.At.Name })
		if i < 0 && len(names) > 0 {
			continue
		}
		if i >= 0 {
			met = append(met, names[i])
		}
		tr, rows = append(tr, trailerOf(l.At.ID, l.On, l.Issue)), append(rows, rowMark+l.Prepared)
	}
	for _, n := range names {
		if !slices.Contains(met, n) {
			return cli.Refuse(errid.ChecksFitsNothingOpen, "nothing is prepared for "+n, "se check --trace names what waits for your yes")
		}
	}
	if len(tr) == 0 {
		return cli.Refuse(errid.ChecksFitsNothingOpen, "nothing waits for your yes", "se check --trace names the open looks")
	}
	tr = say.Once(tr)
	head := "the person says yes to " + say.Counted(len(tr), "look", "looks")
	return answered(x, open, head, head+"\n\n"+strings.Join(say.Once(rows), "\n"), tr, "person", "se fits "+yesOption+" again")
}

// close gives what the part says of the place n, and the trailers that close the open looks at it.
func (p fitsPart) close(n string, open []Look, by string) (what string, tr sio.Trailers, no *cli.Answer) {
	var on, below []string
	itself := false
	for _, l := range open {
		at := l.At.ID
		switch n {
		case l.At.ID, l.At.Name:
		case l.On.ID: // the changed item itself, whole
			if below = append(below, l.At.ID); by == "agent" || p.issue != "" {
				continue
			}
			at, itself, l.On.Part = n, true, ""
		default:
			continue
		}
		tr, on = append(tr, trailerOf(at, l.On, p.issue)), append(on, l.On.FacetName())
	}
	switch on = say.Once(on); {
	case len(on) == 0 && len(below) > 0:
		a := cli.Refuse(errid.ChecksFitsNoReason, n+" is the text that changed: name each place that rests on it", eachPlace(below))
		if p.issue != "" {
			a = cli.Refuse(errid.ChecksFitsNoReason, n+" is the text that changed: name the place that does not fit it", "se fits "+quote.Word(below[0])+" --issue "+p.issue)
		}
		return "", nil, &a
	case len(on) == 0:
		a := cli.Refuse(errid.ChecksFitsNothingOpen, n+" has no open look", "se check --trace names the open ones")
		return "", nil, &a
	case p.issue != "":
		return n + " does not fit " + strings.Join(on, ", ") + ", see issue #" + p.issue, tr, nil
	case itself:
		return n + " means what it did", tr, nil
	}
	return n + " still fits " + strings.Join(on, ", "), tr, nil
}

// openLine says how many looks are open, and names the next one.
func openLine(all []Look) string {
	ls, waits := todo(all), waitLine(all)
	if waits != "" {
		waits = "; " + waits
	}
	if len(ls) == 0 {
		return "nothing is open" + waits
	}
	f := ls[0].Finding()
	return fmt.Sprintf("%d open, next: %s; remedy: %s", len(ls), f.Cause, f.Remedy) + waits
}

// rowMark begins the line of one place in the message of the commit.
const rowMark = "- "
