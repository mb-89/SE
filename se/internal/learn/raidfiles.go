package learn

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/sedoc"
)

// This file is the register that has a file for each entry, raid/<ID>.md, with its fields in the front matter and its text below
// (se-std/item/raid). A project has this one or docs/raid.md: SE goes on with the one that is there, and moves nothing.

// raidDir is the folder of a register with a file for each entry.
const raidDir = "raid/"

// raidFile is the name of the file of an entry.
var raidFile = regexp.MustCompile(`^([A-Z]+)([0-9]+)\.md$`)

// raidFiles gives the files of the entries in raid/, in the order of their IDs; none where the register is docs/raid.md. A project
// with both has two registers: SE says so and changes neither.
func raidFiles(f sio.Files) ([]string, error) {
	names, err := f.List(strings.TrimSuffix(raidDir, "/"))
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	names = slices.DeleteFunc(slices.Clone(names), func(n string) bool { return !raidFile.MatchString(path.Base(n)) })
	if len(names) == 0 {
		return nil, nil
	}
	slices.SortFunc(names, func(a, b string) int {
		x, y := raidFile.FindStringSubmatch(path.Base(a)), raidFile.FindStringSubmatch(path.Base(b))
		if x[1] != y[1] {
			return strings.Compare(x[1], y[1])
		}
		n, _ := strconv.Atoi(x[2])
		m, _ := strconv.Atoi(y[2])
		return n - m
	})
	for i, n := range names {
		names[i] = raidDir + path.Base(n)
	}
	if _, err := f.Read(raidPath); err == nil {
		return nil, &sio.Refused{Msg: "the project has two registers, " + raidPath + " and " + raidDir}
	} else if !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	return names, nil
}

// IsEntry says whether p is the file of an entry.
func IsEntry(p string) bool {
	return strings.HasPrefix(p, raidDir) && path.Dir(p)+"/" == raidDir && raidFile.MatchString(path.Base(p))
}

// EntryProblems gives what is wrong in the file p of an entry, as RaidProblems does for the rows of docs/raid.md.
func EntryProblems(p string, b []byte) ([]Problem, error) {
	e, state, err := entryOf(p, b)
	if err != nil {
		_, cause, _, _ := api.AsRefusal(err)
		return []Problem{{1, "SE cannot read the entry: " + cmp.Or(cause, err.Error()), "write its fields between two lines ---, each as <name>: <value>"}}, nil
	}
	form, err := raidForm()
	if err != nil {
		return nil, err
	}
	front, _ := keep.Cut(b)
	line := func(field string) int { // of the field in the file; the first line for one that is not there
		for i, l := range strings.Split(front.Head, "\n") {
			if strings.HasPrefix(l, field+":") {
				return i + 2
			}
		}
		return 1
	}
	var head struct{ ID string }
	_ = yaml.Unmarshal([]byte(front.Head), &head) // entryOf has read it
	var out []Problem
	add := func(line int, cause, remedy string) { out = append(out, Problem{line, cause, remedy}) }
	id, kind := e[0], e[1]
	if head.ID != id {
		add(line("id"), "the file "+id+".md has the ID "+strconv.Quote(head.ID), "write id: "+id+", or give the file the name of its ID")
	}
	if prefix(kind) == "" {
		add(line("type"), "the entry "+id+" has the type "+strconv.Quote(kind)+", which the register does not have", "use "+strings.Join(kinds(), ", "))
		e[1] = "issue" // the type with no rule of its own: the other fields are read all the same
	} else if _, ok := numberOf(id, kind); !ok {
		add(line("type"), "the entry "+id+" is no "+prefix(kind)+" and a number, as the ID of a "+kind+" is", "correct the type, or give the entry the next free ID that starts with "+prefix(kind))
	}
	if kind == "debt" && e[2] != "" && !repays(e[2]) {
		add(line("type"), "the entry "+id+" is a debt and does not name its repayment", `write "Repayment: <how and when>" into its text`)
	}
	for _, x := range form.Check(e.instance(state), sedoc.Complete) {
		field, _, _ := strings.Cut(strings.TrimPrefix(x.Path, "/"), "/")
		if field == "body" {
			add(1, "the entry "+id+" has no text", "write what it is below its fields")
			continue
		}
		add(line(field), "the entry "+id+": the field "+field+" is "+x.Observed, "the template allows "+x.Allowed)
	}
	return out, nil
}

// raidPlace names the register of the project, for a reader.
func raidPlace(f sio.Files) string {
	if names, err := raidFiles(f); err == nil && len(names) > 0 {
		return raidDir
	}
	return raidPath
}

// entryOf reads the file of an entry: its cells, as docs/raid.md has them, and its state; "" for an open one.
func entryOf(p string, b []byte) (e entry, state string, err error) {
	front, ok := keep.Cut(b)
	var head struct {
		ID, Type, State, From, Tripwire, Fallback, Check string
		Probability, Impact                              any
	}
	if !ok {
		return e, "", api.Unreadable{Path: p, Format: "yaml", Cause: "it has no front matter"}
	}
	if err := yaml.Unmarshal([]byte(front.Head), &head); err != nil {
		return e, "", api.Unreadable{Path: p, Format: "yaml", Cause: err.Error()}
	}
	number := func(v any) string {
		if v == nil {
			return ""
		}
		return fmt.Sprint(v)
	}
	if head.State == "open" {
		head.State = ""
	}
	id := strings.TrimSuffix(path.Base(p), ".md") // its name is its ID
	return entry{id, head.Type, leadOf(front.Body), number(head.Probability), number(head.Impact), head.Tripwire, head.Fallback, head.From, head.Check}, head.State, nil
}

// section begins a section of the text of an entry.
var section = regexp.MustCompile(`(?m)^#{1,6}\s`)

// leadOf gives the text of an entry before its first section, on one line.
func leadOf(body string) string {
	if at := section.FindStringIndex(body); at != nil {
		body = body[:at[0]]
	}
	return strings.Join(strings.Fields(body), " ")
}

// loadFiles reads the entries of the files, and which of them are closed.
func loadFiles(f sio.Files, names []string) ([]entry, map[string]bool, error) {
	var rows []entry
	closed := map[string]bool{}
	for _, n := range names {
		b, err := f.Read(n)
		if err != nil {
			return nil, nil, err
		}
		e, state, err := entryOf(n, b)
		if err != nil {
			return nil, nil, err
		}
		rows = append(rows, e)
		closed[e[0]] = state != "" && state != "accepted"
	}
	return rows, closed, nil
}

// setFields gives the file b of an entry with the fields that differ between was and now, and with the state when there is one. The text
// stands before the first section. All else stays as it is.
func setFields(b []byte, was, now entry, state string) ([]byte, error) {
	front, ok := keep.Cut(b)
	if !ok {
		return nil, keep.Lost{Cause: "the entry has no front matter"}
	}
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(front.Head), &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, keep.Lost{Cause: "the front matter is no YAML map"}
	}
	m := doc.Content[0]
	set := func(key, value string) {
		v := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
		if _, err := strconv.Atoi(value); err == nil && (key == "probability" || key == "impact") {
			v.Tag = "!!int"
		}
		for i := 0; i < len(m.Content); i += 2 {
			if m.Content[i].Value == key {
				m.Content[i+1] = v
				return
			}
		}
		m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
	}
	for i, field := range fields() {
		if i > 0 && field != "body" && was[i] != now[i] {
			set(field, now[i])
		}
	}
	if state != "" {
		set("state", state)
	}
	head, err := keep.YAML([]byte(front.Head), &doc)
	if err != nil {
		return nil, err
	}
	front.Head = string(head)
	if was[2] != now[2] {
		rest := ""
		if at := section.FindStringIndex(front.Body); at != nil {
			rest = "\n" + front.Body[at[0]:]
		}
		front.Body = keep.Like(front.Head, "\n"+now[2]+"\n"+rest)
	}
	return front.Bytes(), nil
}

// newEntry gives the file of a new entry.
func newEntry(e entry) ([]byte, error) {
	b := []byte("---\nid: " + e[0] + "\ntemplate: se-std/item/raid\ntype: " + e[1] + "\n---\n\n" + e[2] + "\n")
	return setFields(b, entry{e[0], e[1], e[2]}, e, "open")
}

// addFile is se raid add for a register with a file for each entry: the next ID of its type, and its file.
func addFile(x sio.IO, names []string, e entry) cli.Answer {
	fail := func(err error) cli.Answer {
		if id, cause, remedy, ok := api.AsRefusal(err); ok {
			return cli.Refuse(id, cause, remedy)
		}
		return cli.Fail(errid.StateWrite, "cannot add to "+raidDir+" ("+err.Error()+")", "check "+raidDir+", then se raid add again")
	}
	// An ID is never used again, also when its file is gone: Git has the name of each file that ever was. A history that cannot be read
	// stops the act.
	if x.VCS != nil {
		if _, err := x.VCS.Head("HEAD"); err == nil {
			cs, err := x.VCS.Log("HEAD")
			if err != nil {
				return fail(err)
			}
			for _, c := range cs {
				for _, p := range c.Files {
					if IsEntry(p) {
						names = append(names, p)
					}
				}
			}
		} else if !errors.Is(err, sio.ErrNotFound) {
			return fail(err)
		}
	}
	top := 0
	for _, n := range names {
		if m := raidFile.FindStringSubmatch(path.Base(n)); m[1] == prefix(e[1]) {
			i, _ := strconv.Atoi(m[2])
			top = max(top, i)
		}
	}
	for { // another session may take the ID at the same time
		top++
		e[0] = fmt.Sprintf("%s%d", prefix(e[1]), top)
		b, err := newEntry(e)
		if err != nil {
			return fail(err)
		}
		taken := false
		err = x.Files.Update(raidDir+e[0]+".md", owner, func(old []byte) ([]byte, error) {
			if taken = old != nil; taken {
				return nil, nil
			}
			return b, nil
		})
		if err != nil {
			return fail(err)
		}
		if !taken {
			return cli.Result(e[0] + " added")
		}
	}
}

// updateFile changes the file of the entry id: change gets the entry and its state, and gives the new entry and state, or a refusal.
func updateFile(x sio.IO, names []string, id, verb, done string, change func(e entry, state string) (entry, string, *cli.Answer)) cli.Answer {
	rows, closed, err := loadFiles(x.Files, names)
	if err == nil {
		if _, no := open(rows, closed, id, raidDir); no != nil {
			return *no
		}
		var refusal *cli.Answer
		err = x.Files.Update(raidDir+id+".md", owner, func(old []byte) ([]byte, error) {
			e, state, err := entryOf(raidDir+id+".md", old)
			if err != nil {
				return nil, err
			}
			now, next, no := change(e, state)
			if refusal = no; no != nil {
				return nil, nil
			}
			return setFields(old, e, now, next)
		})
		if err == nil && refusal != nil {
			return *refusal
		}
	}
	if id, cause, remedy, ok := api.AsRefusal(err); ok {
		return cli.Refuse(id, cause, remedy)
	}
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot "+verb+" "+id+" in "+raidDir+" ("+err.Error()+")", "check "+raidDir+id+".md, then se raid "+verb+" again")
	}
	return cli.Result(done)
}

// changed gives the entry e with the values of the command, or the refusal.
func changed(e entry, args []string, form *sedoc.Template) (entry, *cli.Answer) {
	was, id := e, e[0]
	refuse := func(cause, remedy string) (entry, *cli.Answer) {
		a := cli.Refuse(errid.LearnRaidEntry, cause, remedy)
		return e, &a
	}
	cause := options(&e, args)
	if text := strings.HasPrefix(args[0], "--"); cause == "" && e[2] != was[2] && (text || e[2] != strings.Join(strings.Fields(args[0]), " ")) {
		cause = "a word stands beside the options, and it would become the text of " + id + ": " + e[2] + "; put each value in quotes"
	}
	if cause == "" && e[2] == "" {
		cause = "the entry has no text"
	}
	if cause != "" {
		return refuse(cause, changeUsage)
	}
	if wrong := form.Check(e.instance(""), sedoc.Complete); len(wrong) > 0 {
		a := refusedRaid(e, wrong)
		a.Note.Remedy = changeUsage
		return e, &a
	}
	if e == was {
		return refuse(id+" has these values already", "nothing to do")
	}
	return e, nil
}

// endFile is se raid close and se raid accept for a register with a file for each entry: the state of the entry says what became of it.
// Git has who and when.
func endFile(x sio.IO, names []string, id, state, why string) cli.Answer {
	next := "accepted"
	if state == "closed" {
		next = "closed: " + why
		if m := livesOn.FindStringSubmatch(why); m != nil {
			rows, closed, err := loadFiles(x.Files, names)
			if err != nil {
				return cli.Fail(errid.StateRead, "cannot read "+raidDir+" ("+err.Error()+")", "repair the file, then se raid close again")
			}
			if _, no := open(rows, closed, m[2], raidDir); no != nil || m[2] == id {
				return cli.Refuse(errid.LearnRaidUnknown, id+" cannot be "+m[1]+" "+m[2]+": the register has no other open entry "+m[2], "name an entry that is open")
			}
			next = m[1] + " " + m[2]
			if rest := strings.TrimLeft(strings.TrimPrefix(why, m[0]), ": "); rest != "" {
				if m[1] == "merged into" { // its state is the ID alone, and no word goes lost
					return cli.Refuse(errid.LearnRaidEntry, "the state of a merged entry has no room for more words: "+rest, `se raid close `+id+` --reason "`+next+`"; se raid change `+id+` "<text>" takes the words first`)
				}
				next += ": " + rest
			}
		}
	}
	done := id + " " + state
	if state == "accepted" {
		done += "; its file has no field for the reason, so write it into the commit: " + why
	}
	return updateFile(x, names, id, map[string]string{"closed": "close", "accepted": "accept"}[state], done, func(e entry, was string) (entry, string, *cli.Answer) {
		if was == next {
			a := cli.Refuse(errid.LearnRaidClosed, id+" is accepted already", "nothing to do")
			return e, "", &a
		}
		return e, next, nil
	})
}
