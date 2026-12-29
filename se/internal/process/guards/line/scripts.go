package line

import (
	"path"
	"slices"
	"strings"

	"se/internal/process/guards/shell"
)

// Script is a script file that a line runs, with its text.
type Script struct {
	Path, Text string // the path as targets are given
	Pwsh       bool
}

// The limits of all the scripts that the guard reads for one line: their size in bytes, the simple commands in them, and
// how often a script is run. The verdict must come before the hook stops waiting, for with no verdict the line passes.
const (
	maxScripts  = 64 << 10
	maxCommands = 500
	maxRuns     = 32
)

// scripts reads the scripts that a line runs.
type scripts struct {
	read   func(p string, max int64) ([]byte, error)
	left   int               // the bytes that may still be read or run
	cmds   int               // the commands of the scripts so far
	inside bool              // the line that is read now is a script
	texts  map[string]string // the text that the line gave each file; "" where the line does not show it
	piped  string            // the output of the command before a pipe
	found  []Script
}

// Scripts gives the scripts that a shell line runs, and those that they run: with the text that cat, tee, echo or
// printf of the line writes into the file, else with that of the file, which read gives up to a size. It leaves out a
// script that it cannot read, that is too large, or that may not run (shell.Simple): in doubt, no script is judged.
func Scripts(line string, env map[string]string, read func(p string, max int64) ([]byte, error)) []Script {
	s := &scripts{read: read, left: maxScripts, texts: map[string]string{}}
	rd := Reading{rel: func(string) (string, bool) { return "", false }, scripts: s, left: maxText}
	rd.line(line, known(env), "", 0)
	return s.found
}

// text gives the text of the file p now: what the line wrote, else what the disk holds; "" for unknown.
func (s *scripts) text(p string) string {
	if t, ok := s.texts[p]; ok {
		return t
	}
	b, err := s.read(p, int64(s.left))
	if err != nil {
		return ""
	}
	return string(b)
}

// take gives the text of the script p that the line runs now, as bash would have it, and keeps the script; false for one
// that it cannot read, or that was run with this text before.
func (s *scripts) take(p string, ps bool) (string, bool) {
	t := s.text(p)
	if t == "" || len(t) > s.left || len(s.found) == maxRuns || slices.Contains(s.found, Script{p, t, ps}) {
		return "", false
	}
	s.left -= len(t)
	cs, err := shell.Split(t)
	if s.cmds += len(cs); err != nil && !ps || s.cmds > maxCommands {
		return "", false
	}
	s.found = append(s.found, Script{p, t, ps})
	if ps {
		t = FromPwsh(t)
	}
	return t, true
}

// keepers change a file and keep its text.
func keepers() []string { return []string{"chmod", "chown", "chgrp", "touch"} }

// feed keeps what the command c, with the arguments args, writes into the files written. at gives the place of a redirect.
func (s *scripts) feed(c shell.Simple, args, written []string, at func(string) (string, bool)) {
	in := s.piped + strings.Join(c.Bodies, "")
	s.piped = ""
	prog := ""
	if len(args) > 0 {
		prog = path.Base(args[0])
	}
	if slices.Contains(keepers(), prog) {
		return
	}
	var plain []string // the arguments that are no option
	for _, a := range args[min(1, len(args)):] {
		if !strings.HasPrefix(a, "-") {
			plain = append(plain, a)
		}
	}
	out := "" // what the command prints, as far as it is known
	switch {
	case prog == "tee", prog == "cat" && len(plain) == 0:
		out = in
	case prog == "echo":
		if out = strings.Join(plain, " ") + "\n"; slices.Contains(args, "-e") {
			out = strings.ReplaceAll(out, `\n`, "\n")
		}
	case prog == "printf":
		out = strings.ReplaceAll(strings.Join(plain, "\n"), `\n`, "\n")
	}
	appends := map[string]bool{}
	for i, t := range c.Redirects {
		if p, ok := at(t); ok && strings.HasSuffix(c.Ops[i], ">>") {
			appends[p] = true
		}
	}
	for _, p := range written {
		if appends[p] || prog == "tee" && (slices.Contains(args, "-a") || slices.Contains(args, "--append")) {
			s.texts[p] = s.text(p) + out
		} else {
			s.texts[p] = out
		}
		if len(s.texts[p]) > maxScripts { // too large to be read, so its text does not matter
			s.texts[p] = ""
		}
	}
	switch strings.ToLower(prog) { // the commands of PowerShell that write a file: the text is not known
	case "set-content", "add-content", "out-file", "copy-item", "move-item":
		for _, a := range plain {
			if p, ok := at(a); ok {
				s.texts[p] = ""
			}
		}
	}
	if c.Piped {
		s.piped = out
	}
}
