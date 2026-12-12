// Probe for row 6: derive step states (F7.b) and the next step (F7.a) from Git alone (F4.f),
// with one step defined once and used twice with parameters (F43).
package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Def struct{ Name, File string; Inputs []string } // a step definition; ${p} is a parameter
type Use struct{ ID, Def string; Params map[string]string; Reads []string }

var defs = map[string]Def{
	"write": {"write", "process/write.step", []string{"${ch}/draft.md"}},
	"gate":  {"gate", "process/gate.step", []string{"${ch}/draft.md", "${ch}/report.md"}},
}
var uses = []Use{ // the process, in order
	{"ch1.write", "write", map[string]string{"ch": "ch1"}, nil},
	{"ch1.gate", "gate", map[string]string{"ch": "ch1"}, []string{"ch1.write"}},
	{"ch2.write", "write", map[string]string{"ch": "ch2"}, []string{"ch1.gate"}},
	{"ch2.gate", "gate", map[string]string{"ch": "ch2"}, []string{"ch2.write"}},
}

func git(a ...string) string { o, _ := exec.Command("git", a...).Output(); return strings.TrimSpace(string(o)) }

// inputHash: the step definition and its inputs, as Git object ids at HEAD.
func inputHash(u Use) string {
	d := defs[u.Def]
	paths := append([]string{d.File}, d.Inputs...)
	h := sha256.New()
	for _, p := range paths {
		for k, v := range u.Params { p = strings.ReplaceAll(p, "${"+k+"}", v) }
		fmt.Fprintf(h, "%s=%s;", p, git("rev-parse", "HEAD:"+p))
	}
	return fmt.Sprintf("%x", h.Sum(nil))[:12]
}

// checkpoints: the last "SE-Checkpoint: <use> <hash>" trailer per use, newest first in the log.
func checkpoints() map[string]string {
	cp := map[string]string{}
	for _, l := range strings.Split(git("log", "--format=%(trailers:key=SE-Checkpoint,valueonly)"), "\n") {
		f := strings.Fields(l)
		if len(f) == 2 { if _, ok := cp[f[0]]; !ok { cp[f[0]] = f[1] } }
	}
	return cp
}

func main() {
	if len(os.Args) > 2 && os.Args[1] == "hash" { // print the trailer for one use
		for _, u := range uses { if u.ID == os.Args[2] { fmt.Printf("SE-Checkpoint: %s %s\n", u.ID, inputHash(u)) } }
		return
	}
	cp, st, next := checkpoints(), map[string]string{}, ""
	for _, u := range uses {
		s := "green"
		if h, ok := cp[u.ID]; !ok || h != inputHash(u) { s = "out of date" } else {
			for _, r := range u.Reads { if st[r] != "green" { s = "unknown" } }
		}
		st[u.ID] = s
		if s == "out of date" && next == "" { next = u.ID }
		fmt.Printf("%-10s %s\n", u.ID, s)
	}
	if next == "" { fmt.Println("next: done, every step is green") } else { fmt.Println("next:", next) }
}
