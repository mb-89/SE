package learn

import (
	"bytes"
	"maps"
	"path"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/learn/retro"
	"se/internal/sentinel/shell"
)

// committedScripts gives, of all committed files, the scripts of docs/scripts/<branch>/ that the commits of the log brought and that are there still (F54.e), a
// name once: with each folder that has a script of this name, and whether an output, such as count.txt for count.py, stands beside one.
func committedScripts(all []string, log []sio.Commit) (out []retro.Script) {
	brought := map[string]bool{}
	for _, c := range log {
		for _, p := range c.Files {
			if strings.HasPrefix(p, sio.ScriptsDir) {
				brought[p] = true
			}
		}
	}
	all = slices.DeleteFunc(slices.Sorted(slices.Values(all)), func(p string) bool { return !strings.HasPrefix(p, sio.ScriptsDir) })
	by, fresh := map[string]*retro.Script{}, map[string]bool{}
	for _, p := range all {
		folder, name, ok := strings.Cut(strings.TrimPrefix(p, sio.ScriptsDir), "/")
		if !ok || !shell.IsScript(name) {
			continue
		}
		if by[name] == nil {
			by[name] = &retro.Script{Path: p}
		}
		s, stem := by[name], strings.TrimSuffix(p, path.Ext(p))+"."
		s.Work = append(s.Work, folder)
		s.Output = s.Output || slices.ContainsFunc(all, func(o string) bool { return strings.HasPrefix(o, stem) && !shell.IsScript(o) })
		fresh[name] = fresh[name] || brought[p]
	}
	for _, name := range slices.Sorted(maps.Keys(by)) {
		if fresh[name] {
			out = append(out, *by[name])
		}
	}
	return out
}

// withRuns adds to scripts how often the chats ran each one, and each other script that they ran again and again (F22.i). A script
// that a file of the project names, and a test, are the project's own program: the retro proposes nothing for them. A script
// outside the project counts too, for it goes with the machine. all are the committed files.
func withRuns(x sio.IO, scripts []retro.Script, chats []retro.Chat, all []string, isTest func(string) bool) []retro.Script {
	ran := map[string]int{}
	for p, n := range retro.Ran(chats) {
		p = strings.TrimPrefix(p, strings.TrimSuffix(strings.ReplaceAll(x.Dir, `\`, "/"), "/")+"/")
		if !strings.Contains(p, "/") { // the call named only the program
			at := slices.DeleteFunc(slices.Clone(all), func(f string) bool { return path.Base(f) != p })
			if len(at) == 1 {
				p = at[0]
			}
		}
		ran[p] += n
	}
	for _, p := range slices.Sorted(maps.Keys(ran)) {
		i := slices.IndexFunc(scripts, func(s retro.Script) bool { return path.Base(s.Path) == path.Base(p) })
		if i >= 0 && (scripts[i].Path == p || strings.HasPrefix(p, sio.ScratchDir) || strings.HasPrefix(p, sio.ScriptsDir)) {
			scripts[i].Runs += ran[p]
			continue
		}
		if ran[p] < retro.RepeatMin || isTest != nil && isTest(p) {
			continue
		}
		if !path.IsAbs(p) && !sio.Drive(p) {
			if _, err := x.Files.Read(p); err != nil || named(x.Files, all, p) {
				continue
			}
		}
		scripts = append(scripts, retro.Script{Path: p, Runs: ran[p]})
	}
	return scripts
}

// named says whether another of the files, and no kept script, names the script p.
func named(f sio.Files, files []string, p string) bool {
	return slices.ContainsFunc(files, func(o string) bool {
		if o == p || strings.HasPrefix(o, sio.ScriptsDir) || !readable(o) && path.Ext(o) != ".md" {
			return false
		}
		b, err := f.Read(o) // unbatched: a file of this checkout, and only when a script ran again and again
		return err == nil && len(b) <= 1<<20 && bytes.Contains(b, []byte(path.Base(p)))
	})
}
