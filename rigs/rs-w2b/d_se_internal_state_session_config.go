diff --git a/se/internal/state/config.go b/se/internal/state/session/config.go
similarity index 56%
rename from se/internal/state/config.go
rename to se/internal/state/session/config.go
index a9e7ddcaa..89d5e5cc3 100644
--- a/se/internal/state/config.go
+++ b/se/internal/state/session/config.go

-package state
+package session
 
 import (
 	"cmp"
 	"encoding/json"
-	"fmt"
 	"slices"
 	"strings"
 
 	"se/internal/api"
 	"se/internal/cli"
 	"se/internal/errid"
-	"se/internal/install"
 	sio "se/internal/io"
 	"se/internal/io/releases"
 	"se/internal/learn/oplog"
 	"se/internal/process"
 	"se/internal/process/foreign"
+	"se/internal/state"
 	wstate "se/internal/work/state"
 )
 
-// entry is a setting of a layer that differs from its default, or a key the schema does not know.
-type entry struct{ key, text, note string }
-
-// entries lists the settings in force that differ from their defaults, by key; each comes from the first layer
-// that holds it, with who set it and why, or else its default.
-func (s Schema) entries(ls []layer) []entry {
-	var out []entry
-	seen := map[string]bool{}
-	for _, l := range ls {
-		for k, text := range l.keys {
-			if seen[k] {
-				continue
-			}
-			seen[k] = true
-			v, err := s.value(k, text, l.whys[k])
-			switch {
-			case err != nil:
-				out = append(out, entry{k, text, err.Error()})
-			case v != s[k]:
-				note := fmt.Sprintf("default %v", s[k])
-				if l.whys[k] != "" {
-					note = "by the person: " + l.whys[k]
-				}
-				out = append(out, entry{k, fmt.Sprint(v), note})
-			}
-		}
-	}
-	slices.SortFunc(out, func(a, b entry) int { return strings.Compare(a.key, b.key) })
-	return out
-}
-
 // Start is the session start (C25). SE's status band is SE's identity and shows the state (DEC-U4, DEC-U61), so a
 // new or resumed session gets no identity, no mode line and no state (AB5.5). The start gives: a critical line where
 // SE cannot run, with its remedy; and the state, the next step and the last handover after a compaction or a clear,

 // In an SE project it logs the SE version and the harness (C06). In a foreign project it says the mode and what SE
 // does there (C25 use 3; UC6, Q3), and states the house rules (F13.a): no state and no next step steer the agent away from the project's own rules
 // (F13, F14).
-func Start(x sio.IO, schema Schema, ev sio.Event) cli.Answer {
+// verify says what of the installed SE is not in force, and testedOn names the systems that its release was tested on: the setup knows both
+// (install.Verify, install.TestedOn), and the caller hands them in.
+func Start(x sio.IO, schema state.Schema, ev sio.Event, verify func(sio.IO) []string, testedOn []string) cli.Answer {
 	shell := agentShell(x)
-	if Mode(x) != "SE" {
-		lines := shell
-		if !InRepo(x.VCS) { // se new needs a name here
-			lines = append(lines, "mode: no project here yet: not a Git repository. What the person wants to build is a new project: "+
+	if state.Mode(x) != "SE" {
+		switch {
+		case !state.InRepo(x.VCS): // se new needs a name here
+			return cli.Result(strings.Join(append(shell, "mode: no project here yet: not a Git repository. What the person wants to build is a new project: "+
 				"SE's process counts, and it begins with your questions",
-				cmp.Or(wstate.FlowBelow(x.Files), "next: se new <name> (starts an SE project here when the folder is empty, else in a new folder)"))
-		} else {
-			lines = append(lines, "mode: foreign project: SE follows the house rules and writes nothing of its own here")
-			if empty(x.Files) {
-				lines = append(lines, "next: se new (makes it an SE project)")
-			} else {
-				lines = append(lines, mayJoin) // a next step would lead away from the project's rules
-			}
-			if Source(ev) != "resume" && !empty(x.Files) { // a chat that goes on has them; an empty folder has none
+				cmp.Or(wstate.FlowBelow(x.Files), "next: se new <name> (starts an SE project here when the folder is empty, else in a new folder)")), "\n"))
+		case state.Empty(x.Files):
+			return cli.Result(strings.Join(append(shell, foreignMode, "next: se new (makes it an SE project)"), "\n"))
+		case Source(ev) == "resume": // a chat that goes on has the rules
+			return cli.Result(strings.Join(append(shell, foreignMode, mayJoin), "\n"))
+		}
 		rules, err := foreign.Read(x.Files, x.VCS)
-				a := cli.Result(strings.Join(append(lines, rules.Text()), "\n"))
+		a := cli.Result(strings.Join(append(shell, foreignMode, mayJoin, rules.Text()), "\n")) // a next step would lead away from the project's rules
 		if err != nil {
 			a = a.Warn("cannot read all house rules ("+err.Error()+")", "look for them yourself")
 		}
 		return a
 	}
-		}
-		return cli.Result(strings.Join(lines, "\n"))
-	}
-	lines, own := Machinery(x)
+	lines, own := state.Machinery(verify(x))
 	lines = append(lines, shell...)
 	if cause, fix, ok := OnDefault(x.VCS); ok { // the sentinel tells it only with the commit, and se push takes none from there
 		lines = append(lines, cause+": before the first commit, "+fix)

 	var handover string
 	switch Source(ev) {
 	default: // the agent has its context, or needs none: the start says only that the process cannot be read
-		_, err = Model(x.Files, x.VCS)
+		_, err = state.Model(x.Files, x.VCS)
 	case "compact", "clear": // the agent lost its context (F6): the state, and the handover; else se next names it (AB5.7)
 		if st, err = ReadStatus(x); st.Model != nil {
 			lines = append(lines, st.Lines()...)

 			tellShown(x.Files, note)
 		}
 	}
-	if u, ok, _ := ReadUnderWay(x.Files); ok && st.Model == nil { // the state says it too
+	if u, ok, _ := state.ReadUnderWay(x.Files); ok && st.Model == nil { // the state says it too
 		cause, fix := u.Said()
 		lines = append(lines, cause+"; remedy: "+fix)
 	}

 		details = append(details, oplog.TranscriptDetail(ev.Transcript))
 	}
 	found, _ := oplog.Log(x, "hook", "session start", "ok", details...)
-	found = append(found, osSuite(x)...)
+	found = append(found, osSuite(x, testedOn)...)
 	a := cli.Result(strings.Join(lines, "\n")).Report(append(append(found, st.Found...), own)...)
 	if err != nil {
-		a = a.Warn("cannot read the state ("+err.Error()+")", "check "+ModelPath+", then se state")
+		a = a.Warn("cannot read the state ("+err.Error()+")", "check "+state.ModelPath+", then se state")
 	}
 	if herr != nil {
 		a = a.Warn("cannot read the last handover ("+herr.Error()+")", "give "+handoverPath+" the format line of "+handoverFormat+", or move it away")

 	return a
 }
 
+// foreignMode is what the start says in a project that is not SE's.
+const foreignMode = "mode: foreign project: SE follows the house rules and writes nothing of its own here"
+
 // sizeSaid is there once SE said on this machine that the project goes on with the full process.
 const sizeSaid = ".se/size.said.txt"
 
 // SizeNote says once on each machine, at the first start, that the project goes on with the full process though it sets
 // no size; "" else. A project with a process of its own has no size.
 func SizeNote(x sio.IO) string {
-	if Mode(x) != "SE" {
+	if state.Mode(x) != "SE" {
 		return ""
 	}
 	if _, err := x.Files.Read(sizeSaid); err == nil {

 	return []string{"critical: se does not run in the agent's shell (not on its PATH); remedy: add " + bin + " to the PATH"}
 }
 
-// Machinery checks SE's own machinery (C25 use 3): the installation against its lockfile and the shell door in each
-// harness (C01 installed.verify). It gives the critical lines, said before everything, and the finding chk-043 that
-// keeps them, or the closed finding when the check passes.
-func Machinery(x sio.IO) ([]string, api.Finding) {
-	causes := install.Verify(x)
-	if len(causes) == 0 {
-		return nil, api.Closed(machineryRule, "installed SE")
-	}
-	var lines []string
-	for _, c := range causes {
-		lines = append(lines, "critical: "+c+"; remedy: RUNME setup repair")
-	}
-	return lines, api.Finding{Rule: machineryRule, Path: "installed SE", Severity: "critical",
-		Cause: strings.Join(causes, "; "), Remedy: "RUNME setup repair"}
-}
-
-// machineryRule is SE's rule of its own machinery not in force (C05 chk-043).
-const machineryRule = string(errid.SetupBroken)
-
 // osSuite runs the OS door's suite (E7) on an operating system the installed release was not tested on and gives
 // its finding chk-044 (C25 use 4, F40); none on a tested one, when its result is kept (E6 keeps the finding), or
 // when it cannot run. The work goes on either way.
-func osSuite(x sio.IO) []api.Finding {
+func osSuite(x sio.IO, tested []string) []api.Finding {
 	if x.OS == nil {
 		return nil
 	}
-	tested := install.TestedOn()
 	name, _, err := x.OS.Name()
-	if err != nil || slices.Contains(tested, name) || osSuiteKept(x, name) {
+	if err != nil || slices.Contains(tested, name) {
+		return nil
+	}
+	r, err := x.Call("E6.open_findings", json.RawMessage(`{"rule": "`+string(errid.TestOs)+`"}`))
+	kept, _ := r.([]api.Finding)
+	if err == nil && slices.ContainsFunc(kept, func(f api.Finding) bool { return f.Path == "os/"+name }) {
 		return nil
 	}
 	args, _ := json.Marshal(map[string][]string{"tested_on": tested})
-	if f, err := api.Call(x, "E7.os_suite", args); err == nil {
-		if f, ok := f.(api.Finding); ok {
+	r, err = x.Call("E7.os_suite", args)
+	if f, ok := r.(api.Finding); ok && err == nil {
 		return []api.Finding{f}
 	}
-	}
 	return nil
 }
-
-// osSuiteKept tells whether the result of the OS door's suite on that system is kept: its chk-044 (E6). The next
-// start does not run the suite again.
-func osSuiteKept(x sio.IO, name string) bool {
-	r, err := api.Call(x, "E6.open_findings", json.RawMessage(`{"rule": "`+string(errid.TestOs)+`"}`))
-	kept, _ := r.([]api.Finding)
-	return err == nil && slices.ContainsFunc(kept, func(f api.Finding) bool { return f.Path == "os/"+name })
-}
-
-// OffDefault lists the project settings that differ from their defaults, each with who set it and why (C32, Q9: a release reads the project layer and the defaults only), with the findings of the
-// read for the caller to report.
-func OffDefault(x sio.IO, schema Schema) []string {
-	var out []string
-	for _, e := range schema.entries(Read(x, schema, "").ls) {
-		out = append(out, fmt.Sprintf("%s = %s (%s)", e.key, e.text, e.note))
-	}
-	return out
-}
