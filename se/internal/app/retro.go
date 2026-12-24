package app

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/learn/notes"
	retrospect "se/internal/learn/retro"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/state"
	"se/internal/work"
)

// retro is `se retro` and the agent's se_retro (C31, LN2): it writes the report and gives the bottom line and the place.
// This process answers, because the retro reads the project at the call's own folder. A person at a terminal also gets
// the text of the notes that it took; an agent gets their number, which the bottom line has: a note is private.
func retro(x sio.IO, args map[string]any, t cli.Term) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE keeps no retro here", "")
	}
	asked, _ := args["overhaul"].(bool)
	findings, judged := args["findings"].(string)
	var r learn.Retro
	var err error
	switch {
	case judged && asked:
		return cli.Refuse(errid.CliUsage, "--findings starts no retro", "se retro --overhaul, then se retro --findings <findings>")
	case judged:
		r, err = learn.AddFindings(x, findings)
	default:
		r, err = learn.RunRetro(x, learn.Ask{Overhaul: asked, Rules: switchable(), Commands: droppable(x), Live: liveAsk(x), IsTest: checks.IsTest})
	}
	var refused *msg.Refusal
	switch {
	case errors.As(err, &refused):
		return cli.Refuse(refused.ID, refused.Cause, refused.Remedy)
	case err != nil:
		return cli.Fail(errid.LearnRetroFailed, "the retro did not finish: "+err.Error(), "repair what the cause names, then se retro again")
	}
	lines := []string{r.Text}
	if t.In != nil {
		for _, n := range r.Report.Noted {
			lines = append(lines, "note "+n.ID+" ("+n.Session+"): "+strings.Join(strings.Fields(n.Text), " "))
		}
	}
	link := cmp.Or(r.Page, r.Dir+"/manifest.md")
	if t.In == nil {
		if !judged && r.Report.Overhaul != nil {
			lines = append(lines, readsTheProse)
		}
		lines = append(lines, asking(x)...)
	}
	return cli.Result(strings.Join(append(lines, link), "\n"))
}

// readsTheProse is the part of the overhaul that only an agent can do (F22.g, F32): a program finds the same sentence, and no other words for it.
const readsTheProse = "An overhaul reads the prose too. The session starts the agent se-prose-review for it, with the word overhaul and the folder of this report, " +
	"and gives its findings to se_retro."

// asking gives the agent what comes next: it shows the report, and writes the issue in which the person decides. Without
// se-flow no issue can be read, and the person decides in the chat.
func asking(x sio.IO) []string {
	n, ds, err := learn.Decisions(x.Files)
	if err != nil {
		return nil // the report of this run says what is broken
	}
	lines := []string{"Show the report to the person, as a file or beside the chat."}
	flow, err := state.Flow(x.VCS)
	if err != nil {
		return append(lines, "Nobody knows how the person answers it: Git does not say whether se-flow manages the project ("+err.Error()+"). Call again.")
	}
	if !flow {
		open := retrospect.Questions(ds) + retrospect.NoteQuestions(learn.Noted(x.Files))
		if open == "" {
			return append(lines, "Nothing waits for a decision. Ask the person whether they want to say something about it; then call se_retro_answer with their own words.")
		}
		return append(lines, "Ask the person in the chat, and answer nothing for them:", open,
			"They answer as they like. Then call se_retro_answer with their own words, a line for each thing that the words answer: 1 yes for a decision, "+
				"note 1 <their words> for a note. The report took the notes and SE deleted them, so an answer to one is welcome, and none has to come. The report says that the words came through the session.")
	}
	if len(ds) < 2 { // only the last question
		return lines
	}
	return append(lines, "The person decides in an issue. Write one, with node .flow/flow.html new work-item <file>. Its open points are these rows, unchanged:",
		retrospect.Rows(n, ds), "Once the person has answered on it, call se_retro_answer with its number.")
}

// retroAnswer is the agent's se_retro_answer (PG12): it writes the answers of the person into the report of the newest retro.
// The agent names the issue and no answer: SE reads the answers from the issue itself, as se-flow read it from GitHub.
func retroAnswer(x sio.IO, args map[string]any) cli.Answer {
	number, _ := strconv.Atoi(fmt.Sprint(args["issue"]))
	words, _ := args["words"].(string)
	var out []learn.Outcome
	var page string
	var err error
	var issue work.SavedIssue
	flow, no := state.Flow(x.VCS)
	switch {
	case no != nil: // the answer of the person counts in one of the two ways, and nobody knows in which
		err = no
	case flow && (words != "" || number == 0):
		err = msg.Refuse(errid.LearnRetroUnanswered, "an agent hands in no answer of the person here", "the number of the issue on which the person answered",
			"the person answers on the issue; then give its number")
	case !flow && (number != 0 || strings.TrimSpace(words) == ""):
		err = msg.Refuse(errid.LearnRetroUnanswered, "this project has no se-flow, so SE reads no issue", "the words of the person, a line for each decision, such as 1 yes",
			"ask the person in the chat, and give their words")
	case flow:
		if issue, err = work.ReadIssue(x, number); err == nil {
			var said []retrospect.Said
			for _, c := range issue.Person {
				said = append(said, retrospect.Said(c))
			}
			out, page, err = learn.Decide(x, retrospect.ByPerson, issue.Body, said)
		}
	default:
		out, page, err = learn.Decide(x, retrospect.BySession, "", []retrospect.Said{{Body: words, At: x.Clock.Now()}})
	}
	var refused *msg.Refusal
	switch {
	case errors.As(err, &refused):
		cause := refused.Cause
		if refused.ID == errid.LearnRetroUnanswered && issue.Others > 0 {
			cause += fmt.Sprintf("; %d of its comments are of agents or tools, and count for nothing here", issue.Others)
		}
		return cli.Refuse(refused.ID, cause, refused.Remedy)
	case err != nil:
		return cli.Fail(errid.LearnRetroFailed, "the answers are not written: "+err.Error(), "repair what the cause names, then call again")
	}
	var lines []string
	for _, o := range out {
		if o.Refusal != nil {
			lines = append(lines, o.ID+": "+o.Refusal.Error())
			continue
		}
		lines = append(lines, o.Title+": "+o.Text)
		switch {
		case o.Words == "":
		case flow:
			lines = append(lines, keepNote(x, o.Words))
		default: // the session heard them, and a note of them would only come back in the next retro
			lines = append(lines, "They stand in the report. Do now what they ask for; an idea for later is a change request (se change add), and no new note, which the next retro would ask again.")
		}
		if o.Brief != "" {
			lines = append(lines, o.Brief)
		}
	}
	if flow && slices.ContainsFunc(out, func(o learn.Outcome) bool { return o.Brief != "" }) {
		lines = append(lines, "The issue goes to the project with node .flow/flow.html new work-item <file>.")
	}
	if _, ds, err := learn.Decisions(x.Files); err == nil {
		if open := retrospect.Open(ds); len(open) > 0 {
			lines = append(lines, "Still open: "+strings.Join(open, "; ")+".")
		}
	}
	if left := retrospect.NoteQuestions(learn.Noted(x.Files)); left != "" && !flow {
		lines = append(lines, "Did the words answer a note of the report? Then call again with its line, such as note 1 <their words>.", strings.TrimSpace(left))
	}
	if page != "" {
		lines = append(lines, "The report shows the answers: "+page)
	}
	return cli.Result(strings.Join(lines, "\n"))
}

// keepNote keeps the words of the person as a private note of this session, and says what became of them.
func keepNote(x sio.IO, words string) string {
	var session string
	if x.Harness != nil {
		session = x.Harness.Caller(x.Env).Chat
	}
	p, err := x.Hub.Port(cli.ModuleName)
	if err == nil {
		_, err = p.Call(notes.AddName, &msg.Request{Kind: notes.AddName, Actor: "agent", Session: session, Args: map[string]any{"text": words}})
	}
	if err != nil {
		return "It is no note yet: " + err.Error()
	}
	return "It is a private note, too."
}

// droppable gives the commands that this project can drop: those of its tool files, those of a module that its se.yaml names,
// and those of a module whose source it holds, as SE's own repository does. In any other project, SE's own commands are not its
// to drop. Each has the file that brought it, and a text that stands there since then.
func droppable(x sio.IO) []learn.Command {
	ms, err := manifests(x)
	own, err2 := resolve.Load(resolve.Builtin())
	if errors.Join(err, err2) != nil {
		return nil
	}
	if tools := x.Calls["toolfile.shell"]; tools != nil {
		if got, err := tools(x, nil); err == nil && got != nil {
			ms = append(ms, got.(ownTools).Manifests()...)
		}
	}
	mine, answered := commands(), here(x, "")
	var out []learn.Command
	for _, m := range ms {
		source, installed := m.Path(), false
		if slices.ContainsFunc(own, func(o *resolve.Manifest) bool { return o.Element == m.Element }) {
			if _, err := x.Files.Read(source); err != nil {
				continue
			}
		} else if b, err := x.Files.Read(source); err != nil || len(b) == 0 {
			source, installed = sio.ProjectFile, true
		} else if source == sio.ProjectFile { // a tool file that SE refuses: its remedy says what to do
			continue
		}
		for _, c := range m.Commands {
			since := ""
			switch {
			case installed:
				since = m.Element
			case strings.HasSuffix(source, "/module.yaml"):
				since = "name: " + c.Name + "\n"
			}
			out = append(out, learn.Command{Name: c.Name, Sent: mine[c.Name] == nil && answered[c.Request] == nil, Source: source, Since: since})
		}
	}
	return out
}

// switchable gives the ids of the rules a person may switch off: the project's rules, not SE's own failures (se-...).
func switchable() []string {
	var rules []string
	for k := range checks.Settings() {
		if id := strings.TrimSuffix(strings.TrimPrefix(k, "rule."), ".level"); !checks.OwnFault(id) {
			rules = append(rules, id)
		}
	}
	slices.Sort(rules)
	return rules
}
