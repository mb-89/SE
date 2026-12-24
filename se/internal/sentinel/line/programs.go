package line

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"se/internal/sentinel/shell"
)

// The writing programs the sentinel reads (C04 error 3; E6 principle: -C, -d, -o, -t, find -delete, ln; finding 10 of
// the wave 4 review). Each gives what it does to files, as the command names them: absolute, or relative to the
// command's folder.

// effect is what one simple command does to files.
type effect struct {
	writes []string    // the files it writes or removes
	trees  []tree      // the folders it may empty
	links  [][2]string // each link it makes and the file it leads to
	gone   []string    // the files of writes that it takes away: removed, or moved to another name
}

// effects gives what the simple command args does to files.
func effects(args []string) effect {
	if len(args) == 0 {
		return effect{}
	}
	prog := shell.Program(args[0])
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
		ef.writes, ef.trees, ef.gone = c.plain, folders(nil, false, c.plain...), c.plain
	case "chmod", "chown", "chgrp":
		if len(c.plain) > 0 {
			ef.writes = c.plain[1:] // the mode or the owner
		}
	case "dd":
		if i := slices.IndexFunc(c.plain, func(a string) bool { return strings.HasPrefix(a, "of=") }); i >= 0 {
			ef.writes = []string{c.plain[i][len("of="):]}
		}
	case "sed":
		ef = sed(c)
	case "curl":
		ef.writes = curl(c)
	case "wget", "tar", "unzip":
		ef.writes = fetched(prog, c)
	case "find":
		ef = found(args)
	case "sort":
		ef.writes = c.values("o", "output")
	case "uniq":
		if len(c.plain) > 1 {
			ef.writes = c.plain[1:2]
		}
	}
	return ef
}

// copied reads cp, mv, ln, install and rsync. They write the destination: the last argument, a file of the same
// name in a folder destination, or the files in the -t folder; mv removes its sources, install -d makes folders.
// cp -s and -l, ln and rsync --link-dest make links; mv, rsync --remove-source-files and rsync --delete may empty
// folders.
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
		ef.writes, ef.trees, ef.gone = append(ef.writes, sources...), folders(nil, false, sources...), sources
	case "rsync":
		if c.has("remove-source-files") {
			ef.trees = folders(nil, false, sources...)
		}
		if slices.ContainsFunc(c.opts, func(o opt) bool { return strings.HasPrefix(o.name, "del") }) {
			ef.trees = append(ef.trees, folders(nil, false, dest)...)
		}
		for _, d := range c.values("link-dest") {
			ef.links = append(ef.links, [2]string{dest, join(dest, d)})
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
			if symbolic && !isAbs(to) {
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
	named := func(files []string) []string {
		return slices.DeleteFunc(files, func(f string) bool { return f == "-" || f == "" })
	}
	outs = named(outs)
	for i, o := range outs {
		outs[i] = join(c.last("output-dir"), o)
	}
	return append(outs, named(c.values("D", "c", "dump-header", "cookie-jar", "trace", "trace-ascii", "stderr", "libcurl", "etag-save"))...)
}

// fetched gives what wget, tar and unzip write: files they name, and the folder they fill.
// wget writes -O/--output-document, the logs of -o and -a, the cookies of --save-cookies; else each URL's file
// (index.html for none) in -P/--directory-prefix; a recursive download fills that folder. tar writes the archive it
// creates, appends to or changes (-f/--file; "-" is stdout), or extracts into -C/--directory, else its own folder;
// listing and comparing write nothing. unzip extracts into -d, else its own folder; listing, testing and writing to
// stdout (-l, -t, -v, -z, -Z, -p, -c) write nothing.
func fetched(prog string, c command) (files []string) {
	switch prog {
	case "wget":
		files = c.values("o", "a", "output-file", "append-output", "save-cookies")
		prefix := c.last("P", "directory-prefix")
		switch doc := c.last("O", "output-document"); {
		case doc == "-":
		case doc != "":
			files = append(files, doc)
		case c.has("r", "m", "p", "recursive", "mirror", "page-requisites"):
			files = append(files, join(prefix, "."))
		default:
			for _, u := range c.plain {
				files = append(files, join(prefix, cmp.Or(remote(u), "index.html")))
			}
		}
	case "tar":
		mode := ""
		for _, o := range c.opts {
			for m, names := range map[string]string{"extract": "x extract get", "read": "t d list diff compare",
				"write": "c r u A create append update concatenate catenate delete"} {
				if oneOf(names, o.name) {
					mode = m
				}
			}
		}
		if mode == "extract" {
			files = []string{cmp.Or(c.last("C", "directory"), ".")}
		} else if file := c.last("f", "file"); mode == "write" && file != "" && file != "-" {
			files = []string{file}
		}
	case "unzip":
		if !c.has("l", "t", "v", "z", "Z", "p", "c") {
			files = []string{cmp.Or(c.last("d"), ".")}
		}
	}
	return files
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
	return len(t.names) == 0 || slices.ContainsFunc(t.names, func(p string) bool {
		as, _ := path.Match(p, n)
		low, _ := path.Match(p, strings.ToLower(n))
		return as || low
	})
}

// found reads a find command (args[0] is find): it may empty its start folders (-delete, with its name tests), it
// writes the files of -fprint and the like, and -exec and -ok run other commands, which the sentinel cannot read.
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
	if isAbs(t) {
		return clean(t)
	}
	return path.Join(dir, clean(t))
}

// sed reads a sed command: the files -i/--in-place changes (all but the script, when no -e or -f gives it), and the
// files the scripts write (the w and W commands, the w flag of s). The sentinel cannot read a script file (-f) or a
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
	case c.has("sandbox", "f", "file"):
		return ef
	case len(scripts) == 0 && len(c.plain) > 0:
		scripts = c.plain[:1]
	}
	for _, sc := range scripts {
		for _, w := range sedScript(sc) {
			if !quiet(w) {
				ef.writes = append(ef.writes, w)
			}
		}
	}
	return ef
}

// sedLine is the address of a line in a sed script: its number, a step, or the last one.
var sedLine = regexp.MustCompile(`^(?:\$|[0-9+~][0-9]*(?:~[0-9]*)?)`)

// past gives what stands in s after the next d that is not escaped.
func past(s string, d rune) string {
	escaped := false
	for i, r := range s {
		switch {
		case escaped:
			escaped = false
		case r == d:
			return s[i+utf8.RuneLen(r):]
		default:
			escaped = r == '\\'
		}
	}
	return ""
}

// sedScript reads a sed script (GNU sed): the files its w and W commands and the w flag of s write. A file name, a
// label and the text of a, i and c go to the end of the line.
func sedScript(sc string) (files []string) {
	const space = " \t"
	skip := func(set string) { sc = strings.TrimLeft(sc, set) }
	next := func() rune {
		r, n := utf8.DecodeRuneInString(sc)
		sc = sc[n:]
		return r
	}
	to := func(set string) (part string) { // up to the next character of set
		n := strings.IndexAny(sc, set)
		if n < 0 {
			n = len(sc)
		}
		part, sc = sc[:n], sc[n:]
		return part
	}
	address := func() {
		skip(space)
		if n := len(sedLine.FindString(sc)); n > 0 {
			sc = sc[n:]
		} else if strings.HasPrefix(sc, "/") || strings.HasPrefix(sc, `\`) {
			d := next()
			if d == '\\' {
				d = next()
			}
			sc = strings.TrimLeft(past(sc, d), "IM")
		}
		skip(space)
	}
	for {
		skip(" \t\n;")
		if address(); strings.HasPrefix(sc, ",") {
			sc = sc[1:]
			address()
		}
		if strings.HasPrefix(sc, "!") {
			sc = sc[1:]
			skip(space)
		}
		if sc == "" {
			return files
		}
		switch c := next(); c {
		case ':', 'b', 't', 'T', 'v':
			to(";\n")
		case 'a', 'i', 'c':
			for strings.HasSuffix(to("\n"), `\`) && sc != "" { // a line that ends in "\" goes on
				sc = sc[1:]
			}
		case '#', 'r', 'R', 'e':
			to("\n")
		case 'w', 'W':
			skip(space)
			files = append(files, to("\n"))
		case 's', 'y':
			d := next()
			sc = past(past(sc, d), d)
			for c == 's' && sc != "" && !strings.ContainsAny(sc[:1], ";\n}") {
				if next() == 'w' {
					skip(space)
					files = append(files, to("\n"))
				}
			}
		}
	}
}
