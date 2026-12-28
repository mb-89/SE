package app

import (
	"regexp"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/state"
	"se/internal/work"
)

// This file is the check of a gate that the process was followed (PS5.5): each step of the chapter gave its output or says why
// it was skipped (F61.i), and nothing stays that no requirement needs (F61.h).

// followed refuses the end of the preparation s of the gate g while a step of the chapter is not done, or while something in
// the chapter is needed by nothing and the preparation text does not say why it stays. It names all of them at once.
// unseen says that the trace could not be read, so that the second question has no answer.
func followed(x sio.IO, s, g state.Step, model []state.Step, text string) (unseen *cli.Note, refused *cli.Answer) {
	refuse := func(cause, remedy string) (*cli.Note, *cli.Answer) {
		a := cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done; nothing committed: "+cause, remedy+", then se "+s.ID)
		return nil, &a
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		return refuse("the states of the steps cannot be read ("+err.Error()+")", "se state")
	}
	steps := state.ChapterSteps(model, g)
	var lack []string
	for _, c := range steps {
		if !c.Repeatable && !st.Is(c.ID, "green") && !slices.Contains(st.HandIn, c.ID) { // a step that waits for the word of the person holds up no work, and the gate names it
			lack = append(lack, c.ID+" "+lacks(st, c))
		}
	}
	if len(lack) > 0 {
		return refuse("these steps of the chapter are not done: "+strings.Join(lack, "; "), "end each with se and its name")
	}
	free, err := unneeded(x)
	if err != nil {
		return &cli.Note{Cause: "SE did not look for what no requirement needs any more: " + err.Error(), Remedy: "se check --trace"}, nil
	}
	var left []string
	for _, o := range free {
		if _, mine := state.Owner(steps, o.Path); mine && !answered(text, o.ID) {
			left = append(left, o.ID+" ("+o.Path+")")
		}
	}
	if len(left) > 0 {
		return refuse("no requirement needs these any more: "+strings.Join(left, "; "),
			"se check --trace says why; ask the person, and remove them on their yes, or write in the gate preparation why each one stays")
	}
	return nil, nil
}

// unneeded gives what no requirement needs any more, each with its file. The names come from the one trace of the project.
func unneeded(x sio.IO) ([]state.Item, error) {
	ids, err := work.Unneeded(x.Hub)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	all, err := checks.Items(x)
	return slices.DeleteFunc(all, func(it state.Item) bool { return !slices.Contains(ids, it.ID) }), err
}

// lacks says why the step is not done.
func lacks(st state.Status, s state.Step) string {
	switch {
	case st.Waits[s.ID] != "":
		return st.Waits[s.ID]
	case len(st.Missing[s.ID]) > 0:
		return "says too little: " + strings.Join(st.Missing[s.ID], ", ")
	case len(st.Changed[s.ID]) > 0:
		return "changed and was not ended"
	case !slices.Contains(st.Done, s.ID):
		return "has no output in " + state.Places(s)
	}
	return "is out of date"
}

// answered says whether a line of the text is about the thing: it begins with the name, and says something of it.
func answered(text, name string) bool {
	named := regexp.MustCompile("^[\\s>#*|`+-]*" + regexp.QuoteMeta(name) + `($|[^\w/-])`)
	return slices.ContainsFunc(strings.Split(text, "\n"), func(l string) bool {
		return named.MatchString(l) && len(strings.Fields(named.ReplaceAllString(l, " "))) >= 3
	})
}
