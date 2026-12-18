package checks

import (
	"cmp"
	"path"
	"strings"
)

// The writing programs the guard reads (C04 error 3; E6 principle: -C, -d, -o, -t, find -delete, ln; finding 10 of
// the wave 4 review). Each gives what it does to files, as the command names them: absolute, or relative to the
// command's folder.

// effect is what one simple command does to files.
type effect struct {
	writes []string    // the files it writes or removes
	fills  []string    // the folders it writes files into that the guard cannot name (an archive, a recursive copy)
	trees  []tree      // the folders it may empty
	links  [][2]string // each link it makes and the file it leads to
	unread string      // why the guard cannot see what it writes; "" when it can
}

// effects gives what the simple command args does to files.
func effects(args []string) effect {
	if len(args) == 0 {
		return effect{}
	}
	prog := path.Base(args[0])
	g := grammars()[prog]
	if prog == "tar" {
		args = append(args[:1:1], unbundled(args[1:], g.short)...)
	}
	c := g.read(args[1:])
	var ef effect
	switch prog {
	case "cp", "mv", "ln", "install", "rsync":
		ef = copied(prog, c)
	case "tee", "truncate", "touch", "mkdir", "rmdir", "shred":
		ef.writes = c.plain
	case "rm":
		ef.writes, ef.trees = c.plain, folders(nil, false, c.plain...)
	case "chmod", "chown", "chgrp":
		if len(c.plain) > 0 {
			ef.writes = c.plain[1:] // the mode or the owner
		}
	case "dd":
		for _, a := range c.plain {
			if f, ok := strings.CutPrefix(a, "of="); ok {
				ef.writes = []string{f}
				break
			}
		}
	case "sed":
		ef = sed(c)
	case "curl":
		ef.writes = curl(c)
	case "wget", "tar", "unzip":
		files, into := fetched(prog, c)
		ef.writes = files
		if into != "" {
			ef.writes, ef.fills = append(ef.writes, into), []string{into}
		}
	case "find":
		ef = found(args)
	case "sort":
		ef.writes = c.values("o", "output")
	case "uniq":
		if len(c.plain) > 1 {
			ef.writes = c.plain[1:2]
		}
	}
	if u := runs(args); u != "" {
		ef.unread = u
	}
	return ef
}

// runners are the options of the programs the guard reads that run another program, or take what to write from a
// file: the guard cannot see what those write.
func runners() map[string]string {
	return map[string]string{"tar": "--to-command --use-compress-program -I --checkpoint-action --info-script " +
		"--new-volume-script -F", "rg": "--pre", "sort": "--compress-program", "wget": "-e --execute --config",
		"curl": "-K --config"}
}

// runs says why the guard cannot see what a command writes through an option of runners, or "".
func runs(args []string) string {
	prog := path.Base(args[0])
	for _, a := range args[1:] {
		for _, o := range strings.Fields(runners()[prog]) {
			if a == o || strings.HasPrefix(a, o+"=") || len(o) == 2 && strings.HasPrefix(a, o) {
				return prog + " " + o + ", the guard cannot see what it writes"
			}
		}
	}
	return ""
}

// copied reads cp, mv, ln, install and rsync. They write the destination: the last argument, a file of the same
// name in a folder destination, or the files in the -t folder; mv removes its sources, install -d makes folders.
// cp -s and -l, ln and rsync --link-dest make links; a recursive copy of a folder's contents fills the destination;
// mv, rsync --remove-source-files and rsync --delete may empty folders.
func copied(prog string, c command) effect {
	var ef effect
	if prog == "install" && c.has("d", "directory") {
		ef.writes = c.plain
		return ef
	}
	folder := c.last("t", "target-directory")
	sources, dest := c.plain, folder
	if folder == "" {
		if len(c.plain) == 0 {
			return ef
		}
		sources, dest = c.plain[:len(c.plain)-1], c.plain[len(c.plain)-1]
		if prog == "ln" && len(c.plain) == 1 {
			sources, dest = c.plain, "."
		}
	}
	into := folder != "" || strings.HasSuffix(dest, "/") || path.Base(path.Clean(dest)) == "." || path.Clean(dest) == ".."
	ef.writes = []string{dest}
	if into || strings.HasSuffix("/"+path.Clean(dest), "/.se/sessions") {
		for _, s := range sources {
			ef.writes = append(ef.writes, path.Join(dest, path.Base(s)))
		}
	}
	switch prog {
	case "mv":
		ef.writes, ef.trees = append(ef.writes, sources...), folders(nil, false, sources...)
	case "rsync":
		if c.has("remove-source-files") {
			ef.trees = folders(nil, false, sources...)
		}
		for _, o := range c.opts {
			if strings.HasPrefix(o.name, "del") {
				ef.trees = append(ef.trees, folders(nil, false, dest)...)
				break
			}
		}
		for _, d := range c.values("link-dest") {
			ef.links = append(ef.links, [2]string{dest, join(dest, d)})
		}
	}
	whole := prog == "cp" && c.has("no-target-directory", "T")
	recursive := prog == "rsync" || c.has("recursive", "archive", "r", "R", "a")
	for _, s := range sources {
		if (prog == "cp" || prog == "rsync") && recursive && (whole || path.Base(s) == "." || prog == "rsync" && strings.HasSuffix(s, "/")) {
			ef.fills = []string{dest}
		}
	}
	symbolic := prog != "rsync" && c.has("s", "symbolic", "symbolic-link")
	if hard := prog == "ln" || prog == "cp" && c.has("l", "link"); symbolic || hard {
		for _, s := range sources {
			link := dest
			if into || len(sources) > 1 {
				link = path.Join(dest, path.Base(s))
			}
			to := s
			if symbolic && !path.IsAbs(to) {
				to = path.Join(path.Dir(link), to) // a symbolic link's relative target is taken from its folder
			}
			ef.links = append(ef.links, [2]string{link, to})
		}
	}
	return ef
}

// folders gives a tree for each folder.
func folders(names []string, untracked bool, dirs ...string) []tree {
	var out []tree
	for _, d := range dirs {
		out = append(out, tree{d, names, untracked})
	}
	return out
}

// remote is the file name a download of url takes: the last part of its path, query and fragment left out; "" when
// the path names no file.
func remote(url string) string {
	u, _, _ := strings.Cut(url, "?")
	u, _, _ = strings.Cut(u, "#")
	if _, rest, ok := strings.Cut(u, "://"); ok {
		u = rest
	}
	if !strings.Contains(u, "/") || strings.HasSuffix(u, "/") {
		return ""
	}
	return path.Base(u)
}

// curl gives the files curl writes: -o/--output (in --output-dir), -O/--remote-name (the URL's file name),
// -D/--dump-header, -c/--cookie-jar and the trace and log files. "-" is stdout.
func curl(c command) []string {
	outs := c.values("o", "output")
	if c.has("O", "remote-name", "remote-name-all") {
		for _, u := range append(c.values("url"), c.plain...) {
			if n := remote(u); n != "" {
				outs = append(outs, n)
			}
		}
	}
	var out []string
	dir := c.last("output-dir")
	for _, o := range outs {
		if o != "-" && o != "" {
			out = append(out, join(dir, o))
		}
	}
	for _, f := range c.values("D", "c", "dump-header", "cookie-jar", "trace", "trace-ascii", "stderr", "libcurl", "etag-save") {
		if f != "-" && f != "" {
			out = append(out, f)
		}
	}
	return out
}

// fetched gives what wget, tar and unzip write: files they name, and the folder they fill (into, "" for none).
// wget writes -O/--output-document, the logs of -o and -a, the cookies of --save-cookies; else each URL's file
// (index.html for none) in -P/--directory-prefix; a recursive download fills that folder. tar writes the archive it
// creates, appends to or changes (-f/--file; "-" is stdout), or extracts into -C/--directory, else its own folder;
// listing and comparing write nothing. unzip extracts into -d, else its own folder; listing, testing and writing to
// stdout (-l, -t, -v, -z, -Z, -p, -c) write nothing.
func fetched(prog string, c command) (files []string, into string) {
	switch prog {
	case "wget":
		files = c.values("o", "a", "output-file", "append-output", "save-cookies")
		prefix := c.last("P", "directory-prefix")
		switch doc := c.last("O", "output-document"); {
		case doc != "":
			if doc != "-" {
				files = append(files, doc)
			}
		case c.has("r", "m", "p", "recursive", "mirror", "page-requisites"):
			return files, join(prefix, ".")
		default:
			for _, u := range c.plain {
				files = append(files, join(prefix, cmp.Or(remote(u), "index.html")))
			}
		}
		return files, ""
	case "tar":
		mode := ""
		for _, o := range c.opts {
			switch {
			case oneOf("x extract get", o.name):
				mode = "x"
			case oneOf("c r u A create append update concatenate catenate delete", o.name):
				mode = "write"
			case oneOf("t d list diff compare", o.name):
				mode = "read"
			}
		}
		file := c.last("f", "file")
		switch {
		case mode == "x":
			return nil, cmp.Or(c.last("C", "directory"), ".")
		case mode == "write" && file != "" && file != "-":
			return []string{file}, ""
		}
		return nil, ""
	}
	if c.has("l", "t", "v", "z", "Z", "p", "c") { // unzip
		return nil, ""
	}
	return nil, cmp.Or(c.last("d"), ".")
}

// unbundled gives the arguments of tar with the letters of a first word without a dash as options, each value in
// the words after it.
func unbundled(args []string, short string) []string {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return args
	}
	var out []string
	rest := args[1:]
	for _, l := range args[0] {
		out = append(out, "-"+string(l))
		if strings.ContainsRune(short, l) && len(rest) > 0 {
			out, rest = append(out, rest[0]), rest[1:]
		}
	}
	return append(out, rest...)
}

// tree is a folder a command may empty: every file below it whose name passes the name tests (none: every file);
// with untracked, only the files Git does not track.
type tree struct {
	dir       string
	names     []string // -name and -iname patterns, the -iname ones in lower case
	untracked bool
}

// takes says whether a file of the name n below the folder may go.
func (t tree) takes(n string) bool {
	if len(t.names) == 0 {
		return true
	}
	for _, p := range t.names {
		if ok, _ := path.Match(p, n); ok {
			return true
		}
		if ok, _ := path.Match(p, strings.ToLower(n)); ok {
			return true
		}
	}
	return false
}

// found reads a find command (args[0] is find): it may empty its start folders (-delete, with its name tests), it
// writes the files of -fprint and the like, and -exec and -ok run other commands, which the guard cannot read.
func found(args []string) effect {
	var ef effect
	var starts, names []string
	del := false
	i := 1
	for i < len(args) && (oneOf("-H -L -P -D", args[i]) || strings.HasPrefix(args[i], "-O")) {
		if args[i] == "-D" {
			i++
		}
		i++
	}
	for ; i < len(args) && !strings.HasPrefix(args[i], "-") && args[i] != "(" && args[i] != "!"; i++ {
		starts = append(starts, args[i])
	}
	if len(starts) == 0 {
		starts = []string{"."}
	}
	next := func() string {
		if i+1 < len(args) {
			i++
			return args[i]
		}
		return ""
	}
	for ; i < len(args); i++ {
		switch a := args[i]; a {
		case "-delete":
			del = true
		case "-name":
			names = append(names, next())
		case "-iname":
			names = append(names, strings.ToLower(next()))
		case "-fprint", "-fprint0", "-fls":
			ef.writes = append(ef.writes, next())
		case "-fprintf":
			ef.writes = append(ef.writes, next())
			next()
		case "-exec", "-execdir", "-ok", "-okdir":
			ef.unread = "find " + a + ", the guard cannot see what it runs"
		}
	}
	if del {
		ef.writes = append(starts, ef.writes...)
		ef.trees = folders(names, false, starts...)
	}
	return ef
}

// join gives the path t taken from the folder dir ("" for the call's folder); an absolute t stays as it is.
func join(dir, t string) string {
	if path.IsAbs(t) {
		return path.Clean(t)
	}
	return path.Join(dir, t)
}

// sed reads a sed command: the files -i/--in-place changes (all but the script, when no -e or -f gives it), and the
// files the scripts write (the w and W commands, the w flag of s). The guard cannot read a script file (-f) or a
// command that runs a program (e, the e flag of s); --sandbox refuses those commands.
func sed(c command) effect {
	var ef effect
	scripts := c.values("e", "expression")
	given := len(scripts) > 0 || c.has("f", "file")
	if c.has("i", "in-place") {
		ef.writes = c.plain
		if !given && len(c.plain) > 0 {
			ef.writes = c.plain[1:]
		}
	}
	switch {
	case c.has("sandbox"):
		return ef
	case c.has("f", "file"):
		ef.unread = "sed -f, the guard cannot read the script"
		return ef
	case len(scripts) == 0 && len(c.plain) > 0:
		scripts = c.plain[:1]
	}
	for _, sc := range scripts {
		files, runs := sedScript(sc)
		if runs {
			ef.unread = "sed e, the guard cannot see what the command it runs writes"
		}
		for _, w := range files {
			if !quiet(w) {
				ef.writes = append(ef.writes, w)
			}
		}
	}
	return ef
}

// sedScript reads a sed script (GNU sed): the files its w and W commands and the w flag of s write, and whether a
// command runs a program (e, the e flag of s). A file name, a label and the text of a, i and c go to the end of
// the line.
func sedScript(sc string) (files []string, runs bool) {
	rs := []rune(sc)
	i := 0
	more := func() bool { return i < len(rs) }
	skip := func(set string) {
		for more() && strings.ContainsRune(set, rs[i]) {
			i++
		}
	}
	line := func() string { // the rest of the line
		j := i
		for j < len(rs) && rs[j] != '\n' {
			j++
		}
		s := string(rs[i:j])
		i = j
		return s
	}
	until := func(d rune) { // past the next d that is not escaped
		for more() && rs[i] != d {
			if rs[i] == '\\' {
				i++
			}
			i++
		}
		i++
	}
	const space, digits = " \t", "0123456789"
	address := func() {
		skip(space)
		switch {
		case !more():
		case rs[i] == '$':
			i++
		case rs[i] >= '0' && rs[i] <= '9' || rs[i] == '+' || rs[i] == '~':
			i++
			skip(digits)
			if more() && rs[i] == '~' {
				i++
				skip(digits)
			}
		case rs[i] == '/' || rs[i] == '\\':
			d := rs[i]
			if d == '\\' {
				i++
				if !more() {
					return
				}
				d = rs[i]
			}
			i++
			until(d)
			skip("IM")
		}
	}
	for more() {
		skip(" \t\n;")
		address()
		if skip(space); more() && rs[i] == ',' {
			i++
			address()
		}
		if skip(space); more() && rs[i] == '!' {
			i++
			skip(space)
		}
		if !more() {
			break
		}
		c := rs[i]
		i++
		switch c {
		case 'q', 'Q', 'l', 'L':
			skip(space)
			skip(digits)
		case ':', 'b', 't', 'T', 'v':
			for more() && rs[i] != ';' && rs[i] != '\n' {
				i++
			}
		case 'a', 'i', 'c':
			for {
				l := line()
				if !strings.HasSuffix(l, "\\") || !more() {
					break
				}
				i++ // a line that ends in "\" goes on
			}
		case '#', 'r', 'R':
			line()
		case 'w', 'W':
			skip(space)
			files = append(files, line())
		case 'e':
			runs = true
			line()
		case 's', 'y':
			if !more() {
				break
			}
			d := rs[i]
			i++
			until(d)
			until(d)
			for c == 's' && more() && !strings.ContainsRune(";\n}", rs[i]) {
				f := rs[i]
				i++
				switch f {
				case 'e':
					runs = true
				case 'w':
					skip(space)
					files = append(files, line())
				}
			}
		}
	}
	return files, runs
}
