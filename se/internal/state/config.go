package state

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/releases"
	"se/internal/learn"
	"se/internal/process"
	"se/internal/process/foreign"
	"se/internal/settings"
	wstate "se/internal/work/state"
)

// entry is a setting of a layer that differs from its default, or a key the schema does not know.
type entry struct{ key, text, note string }

// entries lists the settings in force that differ from their defaults, by key; each comes from the first layer
// that holds it, with who set it and why, or else its default.
func (s Schema) entries(ls []layer) []entry {
	var out []entry
	seen := map[string]bool{}
	for _, l := range ls {
		for k, text := range l.keys {
			if seen[k] {
				continue
			}
			seen[k] = true
			v, err := s.value(k, text, l.whys[k])
			switch {
			case err != nil:
				out = append(out, entry{k, text, err.Error()})
			case v != s[k]:
				note := fmt.Sprintf("default %v", s[k])
				if l.whys[k] != "" {
					note = "by the person: " + l.whys[k]
				}
				out = append(out, entry{k, fmt.Sprint(v), note})
			}
		}
	}
	slices.SortFunc(out, func(a, b entry) int { return strings.Compare(a.key, b.key) })
	return out
}

// Start is the session start (C25). SE's status band is SE's identity and shows the state (DEC-U4, DEC-U61), so a
// new or resumed session gets no identity, no mode line and no state (AB5.5). The start gives: a critical line where
// SE cannot run, with its remedy; and the state, the next step and the last handover after a compaction or a clear,
// when the agent lost them (F6). Where no commit may stand, as on the default branch, it says so. The other notes have new owners (AB5.7): upgrades and a due retro show on the band,
// the handover is in se next, and se cfg lists the changed settings (C33).
// In an SE project it logs the SE version and the harness (C06). In a foreign project it says the mode and what SE
// does there (C25 use 3; UC6, Q3), and states the house rules (F13.a): no state and no next step steer the agent away from the project's own rules
// (F13, F14).
func Start(x sio.IO, schema Schema, ev sio.Event) cli.Answer {
	shell := agentShell(x)
	if Mode(x) != "SE" {
		lines := shell
		if !InRepo(x.VCS) { // se new needs a name here
			lines = append(lines, "mode: no project here yet: not a Git repository. What the person wants to build is a new project: "+
				"SE's process counts, and it begins with your questions",
				cmp.Or(wstate.FlowBelow(x.Files), "next: se new <name> (starts an SE project here when the folder is empty, else in a new folder)"))
		} else {
			lines = append(lines, "mode: foreign project: SE follows the house rules and writes nothing of its own here")
			if empty(x.Files) {
				lines = append(lines, "next: se new (makes it an SE project)")
			} else {
				lines = append(lines, mayJoin) // a next step would lead away from the project's rules
			}
			if Source(ev) != "resume" && !empty(x.Files) { // a chat that goes on has them; an empty folder has none
				rules, err := foreign.Read(x.Files, x.VCS)
				a := cli.Result(strings.Join(append(lines, rules.Text()), "\n"))
				if err != nil {
					a = a.Warn("cannot read all house rules ("+err.Error()+")", "look for them yourself")
				}
				return a
			}
		}
		return cli.Result(strings.Join(lines, "\n"))
	}
	lines, own := Machinery(x)
	lines = append(lines, shell...)
	if behind := Behind(x); behind != "" {
		lines = append(lines, behind)
	}
	if cause, fix, ok := OnDefault(x.VCS); ok { // the guard tells it only with the commit, and se push takes none from there
		lines = append(lines, cause+": before the first commit, "+fix)
	}
	var st Status
	var err, herr, serr error
	var handover string
	switch Source(ev) {
	default: // the agent has its context, or needs none: the start says only that the process cannot be read
		_, err = Model(x.Files, x.VCS)
		if Source(ev) == "resume" { // the machine may have started again since the chat's last turn
			serr = restore(x, schema, ev.Chat)
		}
	case "compact", "clear": // the agent lost its context (F6): the state, and the handover; else se next names it (AB5.7)
		if st, err = ReadStatus(x); st.Model != nil {
			lines = append(lines, st.Lines()...)
		}
		var note []byte
		handover, note, herr = LastHandover(x.Files)
		if handover != "" && (st.Model == nil || handover != handoverBody(st)) { // a note that only repeats the state is left out
			lines = append(lines, "last handover ("+handoverPath+"):", handover)
			tellShown(x.Files, note)
		}
	}
	if u, ok, _ := ReadUnderWay(x.Files); ok && st.Model == nil { // the state says it too
		cause, fix := u.Said()
		lines = append(lines, cause+"; remedy: "+fix)
	}
	v := cmp.Or(x.Harness.Version(x.Env, ev.Chat, ev.Transcript), "unknown")
	details := []string{"se_version=" + releases.This(), "harness=" + ev.Dialect, "harness_version=" + v}
	if ev.Transcript != "" {
		details = append(details, learn.TranscriptDetail(ev.Transcript))
	}
	found, _ := learn.Log(x, "hook", "session start", "ok", details...)
	found = append(found, osSuite(x)...)
	a := cli.Result(strings.Join(lines, "\n")).Report(append(append(found, st.Found...), own)...)
	if err != nil {
		a = a.Warn("cannot read the state ("+err.Error()+")", "check "+ModelPath+", then se state")
	}
	if serr != nil {
		a = a.Warn("cannot restore the chat settings ("+serr.Error()+")", "type the /se:cfg commands of this chat again")
	}
	if herr != nil {
		a = a.Warn("cannot read the last handover ("+herr.Error()+")", "give "+handoverPath+" the format line of "+handoverFormat+", or move it away")
	}
	if no := handoverLacks(handover); handover != "" && len(no) > 0 {
		a = a.Warn("the last handover does not say all that the next session needs: no "+strings.Join(no, ", no "),
			"write a line for each into "+handoverPath+", such as \""+no[0]+": <what is so now>\"; a handover has the lines "+strings.Join(handoverParts(), ", "))
	}
	return a
}

// sizeSaid is there once SE said on this machine that the project goes on with the full process.
const sizeSaid = ".se/size.said.txt"

// SizeNote says once on each machine, at the first start, that the project goes on with the full process though it sets
// no size; "" else. A project with a process of its own has no size.
func SizeNote(x sio.IO) string {
	if Mode(x) != "SE" {
		return ""
	}
	if _, err := x.Files.Read(sizeSaid); err == nil {
		return ""
	}
	if own, err := process.ModelFiles(x.Files); err != nil || len(own) > 0 || !process.GoesOn(x.Files, x.VCS) {
		return ""
	}
	_ = x.Files.Write(sizeSaid, []byte("said\n"), owner) // else the next start says it again
	return "SE: the commits of this project hold steps of the full process, so it goes on with that one; the setting " +
		process.SizeKey + " in " + settings.ProjectFile + ", small or full, decides it"
}

// Source says what started the session: startup, resume, clear or compact.
func Source(ev sio.Event) string {
	var m struct {
		Source string `json:"source"`
	}
	_ = json.Unmarshal(ev.Raw, &m)
	return m.Source
}

// agentShell puts the installed se on the PATH of the agent's shell (C25; the pilots' se calls failed with exit
// 127). Where the harness gives no file for that and se is not on the PATH, it gives the critical line.
func agentShell(x sio.IO) []string {
	if x.Harness == nil || x.Programs == nil || x.Install == "" {
		return nil
	}
	bin := x.Install + "/bin"
	if x.Harness.Path(x.Env, bin) == nil || x.Programs.OnPath("se", x.Env) {
		return nil
	}
	return []string{"critical: se does not run in the agent's shell (not on its PATH); remedy: add " + bin + " to the PATH"}
}

// Machinery checks SE's own machinery (C25 use 3): the installation against its lockfile and the shell door in each
// harness (C01 installed.verify). It gives the critical lines, said before everything, and the finding chk-043 that
// keeps them, or the closed finding when the check passes.
func Machinery(x sio.IO) ([]string, api.Finding) {
	causes := install.Verify(x)
	if len(causes) == 0 {
		return nil, api.Closed(machineryRule, "installed SE")
	}
	var lines []string
	for _, c := range causes {
		lines = append(lines, "critical: "+c+"; remedy: RUNME setup repair")
	}
	return lines, api.Finding{Rule: machineryRule, Path: "installed SE", Severity: "critical",
		Cause: strings.Join(causes, "; "), Remedy: "RUNME setup repair"}
}

// machineryRule is SE's rule of its own machinery not in force (C05 chk-043).
const machineryRule = string(errid.SetupBroken)

// osSuite runs the OS door's suite (E7) on an operating system the installed release was not tested on and gives
// its finding chk-044 (C25 use 4, F40); none on a tested one, when its result is kept (E6 keeps the finding), or
// when it cannot run. The work goes on either way.
func osSuite(x sio.IO) []api.Finding {
	if x.OS == nil {
		return nil
	}
	tested := install.TestedOn()
	name, _, err := x.OS.Name()
	if err != nil || slices.Contains(tested, name) || osSuiteKept(x, name) {
		return nil
	}
	args, _ := json.Marshal(map[string][]string{"tested_on": tested})
	if f, err := api.Call(x, "E7.os_suite", args); err == nil {
		if f, ok := f.(api.Finding); ok {
			return []api.Finding{f}
		}
	}
	return nil
}

// osSuiteKept tells whether the result of the OS door's suite on that system is kept: its chk-044 (E6). The next
// start does not run the suite again.
func osSuiteKept(x sio.IO, name string) bool {
	r, err := api.Call(x, "E6.open_findings", json.RawMessage(`{"rule": "`+string(errid.TestOs)+`"}`))
	kept, _ := r.([]api.Finding)
	return err == nil && slices.ContainsFunc(kept, func(f api.Finding) bool { return f.Path == "os/"+name })
}

// OffDefault lists the project settings that differ from their defaults, each with who set it and why (C32, Q9: a release reads the project layer and the defaults only), with the findings of the
// read for the caller to report.
func OffDefault(x sio.IO, schema Schema) []string {
	var out []string
	for _, e := range schema.entries(Read(x, schema, "").ls) {
		out = append(out, fmt.Sprintf("%s = %s (%s)", e.key, e.text, e.note))
	}
	return out
}
