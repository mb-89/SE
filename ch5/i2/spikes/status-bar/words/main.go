// Command sewords is a throw-away try kit for AB5 (not SE code). It writes the status bar words that VC2.2 gives
// into a file that the try mod reads. try-real.sh copies it into an export of the VC2.2 branch and builds it there,
// because se/internal/vc can only be imported from inside the se module.
//
//	sewords -dir <checkout> -out <file>            the real words: vc.Resume on the checkout, again every -every
//	                                               (it fetches the checked-out branch on the first read only)
//	sewords -dir <checkout> -out <file> -cases     the seven cases of "Status bar words", one after the other
//	sewords -dir <checkout> -once                  print the file once and stop
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"se/internal/io/git"
	"se/internal/vc"
)

// Status is what the try mod reads: the row, the long form for the hover and the expanded band, one https link.
type Status struct {
	Row   string   `json:"row"`   // the one row under the prompt
	Step  string   `json:"step"`  // the work/state field step: Report.Short()
	Lines []string `json:"lines"` // Report.Lines(): at most four lines
	Link  string   `json:"link"`  // an https page for the details; "" when the checkout has no https remote
	Case  string   `json:"case"`  // "real", or the name of the sample case
	Tick  int      `json:"tick"`  // counts the writes, so the person sees the row refresh
}

func main() {
	dir := flag.String("dir", ".", "the checkout")
	out := flag.String("out", "", "the file to write; default <dir>/.se/status.json")
	cases := flag.Bool("cases", false, "cycle through the seven sample cases")
	once := flag.Bool("once", false, "print once to stdout and stop")
	every := flag.Duration("every", 15*time.Second, "how often to read the checkout again (only the first read fetches)")
	flag.Parse()
	if *out == "" {
		*out = filepath.Join(*dir, ".se", "status.json")
	}
	link := httpsLink(*dir)
	for tick := 1; ; tick++ {
		var s Status
		if *cases {
			name, r := sample(tick)
			s = status(r, name, link)
		} else {
			r, err := vc.Resume(&git.Real{Dir: *dir}, tick == 1) // fetch once, at start (DEC-U60); then no network
			if err != nil {
				s = Status{Row: "SE · " + err.Error(), Step: err.Error(), Case: "error"}
			} else {
				s = status(r, "real", link)
			}
		}
		s.Tick = tick
		b, _ := json.MarshalIndent(s, "", "  ")
		if *once {
			fmt.Println(string(b))
			return
		}
		write(*out, b)
		if *cases {
			time.Sleep(5 * time.Second)
		} else {
			time.Sleep(*every)
		}
	}
}

// status makes the row as AB5 proposes it: "SE · <step words> · Q ? N ? S ? · W ? E ? C ?". The counts stay "?"
// (the work/state default) because no package writes them yet.
func status(r vc.Report, name, link string) Status {
	short := r.Short()
	return Status{Row: "SE · " + short + " · Q ? N ? S ? · W ? E ? C ?", Step: short, Lines: r.Lines(), Link: link, Case: name}
}

// sample gives the seven cases of VC2.2's "Status bar words", through the real Short and Lines.
func sample(tick int) (string, vc.Report) {
	cp := func(step, next string) vc.Checkpoint {
		return vc.Checkpoint{Step: step, Title: step + " sample step", Handover: vc.Handover{Done: step, Next: next}}
	}
	newer := cp("3.4", "3.5")
	all := []struct {
		name string
		r    vc.Report
	}{
		{"checkpoint, nothing after it", vc.Report{Found: true, Last: cp("3.2", "3.3 qualities"), ID: "a1b2c3d4e5"}},
		{"handover only", vc.Report{Found: true, Last: vc.Checkpoint{Title: "handover", Handover: vc.Handover{Open: "3.3", Next: "3.3"}}, ID: "b2c3d4e5f6"}},
		{"nothing next", vc.Report{Found: true, Last: cp("6.4", "none"), ID: "c3d4e5f6a7"}},
		{"work after it", vc.Report{Found: true, Last: cp("3.2", "3.3"), ID: "d4e5f6a7b8", Changed: []string{"a.md", "b.md"}}},
		{"remote is newer", vc.Report{Found: true, Last: cp("3.2", "3.3"), ID: "e5f6a7b8c9", Remote: "origin", Newer: &newer, NewerID: "f6a7b8c9d0"}},
		{"no checkpoint yet", vc.Report{Changed: []string{"a", "b", "c", "d"}}},
		{"offline", vc.Report{Found: true, Last: cp("3.2", "3.3"), ID: "a7b8c9d0e1", Remote: "origin", Warning: "could not resolve host"}},
	}
	c := all[(tick-1)%len(all)]
	return c.name, c.r
}

// httpsLink gives the https page of the checkout's branch on its host, or "" (a remote surface takes https only).
func httpsLink(dir string) string {
	url, err := exec.Command("git", "-C", dir, "remote", "get-url", "origin").Output()
	if err != nil {
		return ""
	}
	u := strings.TrimSuffix(strings.TrimSpace(string(url)), ".git")
	if strings.HasPrefix(u, "git@") {
		u = "https://" + strings.Replace(strings.TrimPrefix(u, "git@"), ":", "/", 1)
	}
	if i := strings.Index(u, "/git/"); i > 0 && strings.HasPrefix(u, "http://") { // a local git proxy: owner/repo after /git/
		u = "https://github.com/" + u[i+len("/git/"):]
	}
	if !strings.HasPrefix(u, "https://") {
		return ""
	}
	if i := strings.Index(u, "@"); i > 0 && i < strings.Index(u[8:], "/")+8 { // drop a user or token in the address
		u = "https://" + u[i+1:]
	}
	b, err := exec.Command("git", "-C", dir, "branch", "--show-current").Output()
	if br := strings.TrimSpace(string(b)); err == nil && br != "" {
		return u + "/tree/" + br
	}
	return u
}

func write(path string, b []byte) {
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err == nil {
		_ = os.Rename(tmp, path)
	}
}
