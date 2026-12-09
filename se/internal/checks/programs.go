package checks

import (
	"cmp"
	"path"
	"strings"
)

// The writing programs the guard reads besides the writers (E6 principle: -C, -d, -o, find -delete; finding 10 of
// the wave 4 review): curl, wget, tar, unzip and find write the files these functions give, as the command names
// them (absolute, or relative to the command's folder). And ln: the links it makes and where they lead.

// fetchers are the programs read here that write only what their options and arguments name.
func fetchers(w string) bool { return oneOf("curl wget tar unzip", w) }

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

// short reads the cluster of short options a ("-sSo"): each letter goes to on; the first letter in takes gets the
// rest of the cluster, or the next word, as its value (next gives it). It stops there.
func short(a, takes string, next func() string, on func(c byte, v string)) {
	for j := 1; j < len(a); j++ {
		if strings.IndexByte(takes, a[j]) < 0 {
			on(a[j], "")
			continue
		}
		v := a[j+1:]
		if v == "" {
			v = next()
		}
		on(a[j], v)
		return
	}
}

// long reads a long option a ("--output=x" or "--output x"): its name and value; valued says whether the name takes
// a value, which then is the next word when it has no "=".
func long(a string, valued func(string) bool, next func() string) (name, value string) {
	name, value, inline := strings.Cut(a[2:], "=")
	if !inline && valued(name) {
		value = next()
	}
	return name, value
}

// words walks the arguments with a next function that moves past the value an option takes.
func words(args []string, each func(a string, next func() string)) {
	for i := 0; i < len(args); i++ {
		each(args[i], func() string {
			if i+1 < len(args) {
				i++
				return args[i]
			}
			return ""
		})
	}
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
func curl(args []string) []string {
	const takes = "AbcCdDeEFHKmoPQrTtuUwxXyYz"
	valued := func(n string) bool {
		return oneOf("output output-dir dump-header cookie-jar trace trace-ascii stderr libcurl etag-save url data "+
			"data-raw data-binary data-urlencode data-ascii json header user-agent referer cookie user request form "+
			"form-string config max-time connect-timeout proxy upload-file write-out range retry retry-delay "+
			"retry-max-time cert key cacert capath limit-rate resolve connect-to oauth2-bearer interface proxy-user "+
			"continue-at ftp-port quote speed-limit speed-time time-cond telnet-option max-filesize max-redirs "+
			"ciphers aws-sigv4 netrc-file unix-socket dns-servers local-port", n)
	}
	var outs, files, urls []string
	dir, named := "", false
	words(args, func(a string, next func() string) {
		switch {
		case strings.HasPrefix(a, "--"):
			name, v := long(a, valued, next)
			switch name {
			case "output":
				outs = append(outs, v)
			case "output-dir":
				dir = v
			case "remote-name", "remote-name-all":
				named = true
			case "dump-header", "cookie-jar", "trace", "trace-ascii", "stderr", "libcurl", "etag-save":
				files = append(files, v)
			case "url":
				urls = append(urls, v)
			}
		case strings.HasPrefix(a, "-") && a != "-":
			short(a, takes, next, func(c byte, v string) {
				switch c {
				case 'O':
					named = true
				case 'o':
					outs = append(outs, v)
				case 'D', 'c':
					files = append(files, v)
				}
			})
		default:
			urls = append(urls, a)
		}
	})
	if named {
		for _, u := range urls {
			if n := remote(u); n != "" {
				outs = append(outs, n)
			}
		}
	}
	var out []string
	for _, o := range outs {
		if o != "-" && o != "" {
			out = append(out, join(dir, o))
		}
	}
	for _, f := range files {
		if f != "-" && f != "" {
			out = append(out, f)
		}
	}
	return out
}

// wget gives the files wget writes: -O/--output-document, the logs of -o and -a, the cookies of --save-cookies;
// else each URL's file (index.html for none) in -P/--directory-prefix; or the folder a recursive download fills.
func wget(args []string) (files []string, into string) {
	const takes = "OoaPeiBtTwUlARDIXQ"
	valued := func(n string) bool {
		return oneOf("output-document output-file append-output directory-prefix execute input-file base tries "+
			"timeout wait user-agent level accept reject domains include-directories exclude-directories quota "+
			"header user password post-data post-file body-data body-file referer load-cookies save-cookies", n)
	}
	var out, urls []string
	doc, prefix, deep := "", "", false
	set := func(name, v string) {
		switch name {
		case "O", "output-document":
			doc = v
		case "o", "a", "output-file", "append-output", "save-cookies":
			out = append(out, v)
		case "P", "directory-prefix":
			prefix = v
		case "r", "m", "p", "recursive", "mirror", "page-requisites":
			deep = true
		}
	}
	words(args, func(a string, next func() string) {
		switch {
		case strings.HasPrefix(a, "--"):
			set(long(a, valued, next))
		case strings.HasPrefix(a, "-") && a != "-":
			short(a, takes, next, func(c byte, v string) { set(string(c), v) })
		default:
			urls = append(urls, a)
		}
	})
	switch {
	case doc != "":
		if doc != "-" {
			out = append(out, doc)
		}
	case deep:
		return out, join(prefix, ".")
	default:
		for _, u := range urls {
			out = append(out, join(prefix, cmp.Or(remote(u), "index.html")))
		}
	}
	return out, ""
}

// tar gives what tar writes: the archive it creates, appends to or changes (-f/--file; "-" is stdout), or the folder
// it extracts into (-C/--directory, else its own). Listing and comparing write nothing. The first word may hold the
// letters without a dash, their values in the words after it.
func tar(args []string) (files []string, into string) {
	const takes = "fCbTXgKNVHLFI"
	valued := func(n string) bool {
		return oneOf("file directory blocking-factor files-from exclude-from listed-incremental starting-file newer "+
			"after-date label format tape-length info-script use-compress-program owner group mode mtime", n)
	}
	mode, file, dir := "", "", "."
	set := func(name, v string) {
		switch name {
		case "x", "extract", "get":
			mode = "x"
		case "c", "r", "u", "A", "create", "append", "update", "concatenate", "catenate", "delete":
			mode = "write"
		case "t", "d", "list", "diff", "compare":
			mode = "read"
		case "f", "file":
			file = v
		case "C", "directory":
			dir = v
		}
	}
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		letters, rest := args[0], args[1:]
		for j := 0; j < len(letters); j++ {
			v := ""
			if strings.IndexByte(takes, letters[j]) >= 0 && len(rest) > 0 {
				v, rest = rest[0], rest[1:]
			}
			set(letters[j:j+1], v)
		}
		args = rest
	}
	words(args, func(a string, next func() string) {
		switch {
		case strings.HasPrefix(a, "--"):
			set(long(a, valued, next))
		case strings.HasPrefix(a, "-") && a != "-":
			short(a, takes, next, func(c byte, v string) { set(string(c), v) })
		}
	})
	switch {
	case mode == "x":
		return nil, dir
	case mode == "write" && file != "" && file != "-":
		return []string{file}, ""
	}
	return nil, ""
}

// unzip gives the folder unzip extracts into: -d, else its own; listing, testing and writing to stdout (-l, -t,
// -v, -z, -Z, -p, -c) write nothing ("").
func unzip(args []string) string {
	dir, quiet := ".", false
	words(args, func(a string, next func() string) {
		if strings.HasPrefix(a, "-") && a != "-" {
			short(a, "d", next, func(c byte, v string) {
				switch {
				case c == 'd':
					dir = v
				case strings.IndexByte("ltvzZpc", c) >= 0:
					quiet = true
				}
			})
		}
	})
	if quiet {
		return ""
	}
	return dir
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

// finding is what a find command does: its start folders, its name tests, whether it deletes, the files -fprint
// and the like write, and why the guard cannot read it ("" when it can: -exec and -ok run other commands).
type finding struct {
	starts, names, files []string
	del                  bool
	unread               string
}

// found reads a find command (args[0] is find).
func found(args []string) finding {
	var f finding
	i := 1
	for i < len(args) && (oneOf("-H -L -P -D", args[i]) || strings.HasPrefix(args[i], "-O")) {
		if args[i] == "-D" {
			i++
		}
		i++
	}
	for ; i < len(args) && !strings.HasPrefix(args[i], "-") && args[i] != "(" && args[i] != "!"; i++ {
		f.starts = append(f.starts, args[i])
	}
	if len(f.starts) == 0 {
		f.starts = []string{"."}
	}
	words(args[min(i, len(args)):], func(a string, next func() string) {
		switch a {
		case "-delete":
			f.del = true
		case "-name":
			f.names = append(f.names, next())
		case "-iname":
			f.names = append(f.names, strings.ToLower(next()))
		case "-fprint", "-fprint0", "-fls":
			f.files = append(f.files, next())
		case "-fprintf":
			f.files = append(f.files, next())
			next()
		case "-exec", "-execdir", "-ok", "-okdir":
			f.unread = "find " + a + ", the guard cannot see what it runs"
		}
	})
	return f
}

// trees gives the folders a command run in the folder at may empty: those of find -delete, what rm and rsync
// --remove-source-files remove, the sources mv takes away, the destination of rsync --delete; the untracked files
// that git stash --all and git clean -d -x take.
func trees(at string, args []string) []tree {
	if len(args) == 0 || at == unknownDir {
		return nil
	}
	var out []tree
	add := func(names []string, untracked bool, dirs ...string) {
		for _, d := range dirs {
			out = append(out, tree{join(at, d), names, untracked})
		}
	}
	prog, opts := path.Base(args[0]), map[string]bool{}
	plain, folder := plainOf(args[1:], writers()[prog], opts)
	switch prog {
	case "find":
		if f := found(args); f.del {
			add(f.names, false, f.starts...)
		}
	case "rm":
		add(nil, false, plain...)
	case "mv":
		if folder == "" && len(plain) > 0 {
			plain = plain[:len(plain)-1]
		}
		add(nil, false, plain...)
	case "rsync":
		if len(plain) == 0 {
			break
		}
		if opts["remove-source-files"] {
			add(nil, false, plain[:len(plain)-1]...)
		}
		for o := range opts {
			if strings.HasPrefix(o, "del") {
				add(nil, false, plain[len(plain)-1])
				break
			}
		}
	case "git":
		dir, _ := gitFolder(at, args)
		sub, rest, _ := gitSub(args[1:])
		letters := map[rune]bool{}
		for _, a := range rest {
			switch {
			case a == "--all":
				letters['a'] = true
			case a == "--dry-run":
				letters['n'] = true
			case len(a) > 1 && a[0] == '-' && a[1] != '-':
				for _, c := range a[1:] {
					letters[c] = true
				}
			}
		}
		stash := sub == "stash" && (len(rest) == 0 || oneOf("push save", rest[0]) || strings.HasPrefix(rest[0], "-"))
		if stash && letters['a'] || sub == "clean" && letters['d'] && (letters['x'] || letters['X']) && !letters['n'] {
			out = append(out, tree{dir, nil, true})
		}
	}
	return out
}

// plainOf gives the arguments of a writer that are no options, and the folder of -t/--target-directory; each long
// option goes into opts (its name, a unique start of it as written).
func plainOf(args []string, takes string, opts map[string]bool) (plain []string, folder string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			return append(plain, args[i+1:]...), folder
		case strings.HasPrefix(a, "-") && a != "-":
			name, v, n := writerOption(args[i:], takes)
			i += n - 1
			if name == "t" || name == "target-directory" {
				folder = v
			}
			if strings.HasPrefix(a, "--") {
				opts[name] = true
			}
		default:
			plain = append(plain, a)
		}
	}
	return plain, folder
}

// fills gives the folders a command writes files into that the guard cannot name: what tar and unzip extract, a
// recursive download of wget, the contents of a folder that rsync (a source that ends in "/") or a recursive cp (a
// source "<dir>/." or -T) copies.
func fills(args []string) []string {
	if len(args) == 0 {
		return nil
	}
	prog, opts := path.Base(args[0]), map[string]bool{}
	var into string
	switch prog {
	case "tar":
		_, into = tar(args[1:])
	case "unzip":
		into = unzip(args[1:])
	case "wget":
		_, into = wget(args[1:])
	case "rsync", "cp":
		plain, folder := plainOf(args[1:], writers()[prog], opts)
		dest := folder
		if dest == "" && len(plain) > 0 {
			dest, plain = plain[len(plain)-1], plain[:len(plain)-1]
		}
		whole := prog == "cp" && (opts["no-target-directory"] || shortSet(args[1:], 'T'))
		recursive := prog == "rsync" || opts["recursive"] || opts["archive"] || shortSet(args[1:], 'r', 'R', 'a')
		for _, s := range plain {
			if recursive && (whole || path.Base(s) == "." || prog == "rsync" && strings.HasSuffix(s, "/")) {
				into = dest
			}
		}
	}
	if into == "" {
		return nil
	}
	return []string{into}
}

// shortSet says whether a cluster of short options in args holds one of the letters (the options with a value
// are not told apart: a value that starts with "-" is rare).
func shortSet(args []string, letters ...rune) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		if len(a) > 1 && a[0] == '-' && a[1] != '-' && strings.ContainsAny(a[1:], string(letters)) {
			return true
		}
	}
	return false
}

// linked gives each link that ln, cp -s or -l, or rsync --link-dest makes and the file it leads to, relative to the
// command's folder: a symbolic link's relative target is taken from the link's folder, a hard link's from the
// command's; rsync's folder is taken from its destination.
func linked(args []string) [][2]string {
	if len(args) == 0 {
		return nil
	}
	prog := path.Base(args[0])
	if prog == "rsync" {
		return linkDest(args[1:])
	}
	if prog != "ln" && prog != "cp" {
		return nil
	}
	var plain []string
	folder, symbolic, hard := "", false, prog == "ln"
	for i := 1; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			plain = append(plain, args[i+1:]...)
			i = len(args)
		case a == "--symbolic" || a == "--symbolic-link":
			symbolic = true
		case a == "--link":
			hard = true
		case len(a) > 1 && a[0] == '-' && a[1] != '-':
			short(a, "St", func() string {
				if i+1 < len(args) {
					i++
					return args[i]
				}
				return ""
			}, func(c byte, v string) {
				switch {
				case c == 's':
					symbolic = true
				case c == 'l' && prog == "cp":
					hard = true
				case c == 't':
					folder = v
				}
			})
		case strings.HasPrefix(a, "-") && a != "-":
			if name, v, n := writerOption(args[i:], "St"); name == "target-directory" {
				folder, i = v, i+n-1
			} else {
				i += n - 1
			}
		default:
			plain = append(plain, a)
		}
	}
	if !symbolic && !hard {
		return nil
	}
	var out [][2]string
	add := func(link, to string) {
		if symbolic && !path.IsAbs(to) {
			to = path.Join(path.Dir(link), to)
		}
		out = append(out, [2]string{link, to})
	}
	switch {
	case folder != "":
		for _, s := range plain {
			add(path.Join(folder, path.Base(s)), s)
		}
	case len(plain) == 1 && prog == "ln":
		add(path.Base(plain[0]), plain[0])
	case len(plain) > 1:
		dest, sources := plain[len(plain)-1], plain[:len(plain)-1]
		for _, s := range sources {
			link := dest
			if len(sources) > 1 || strings.HasSuffix(dest, "/") || path.Base(path.Clean(dest)) == "." || path.Clean(dest) == ".." {
				link = path.Join(dest, path.Base(s))
			}
			add(link, s)
		}
	}
	return out
}

// linkDest gives the links rsync --link-dest makes: hard links in the destination (the last argument) to the
// files of the folder it names, a relative one taken from the destination.
func linkDest(args []string) [][2]string {
	var dirs, plain []string
	words(args, func(a string, next func() string) {
		switch {
		case a == "--link-dest":
			dirs = append(dirs, next())
		case strings.HasPrefix(a, "--link-dest="):
			dirs = append(dirs, strings.TrimPrefix(a, "--link-dest="))
		case !strings.HasPrefix(a, "-"):
			plain = append(plain, a)
		}
	})
	if len(plain) == 0 {
		return nil
	}
	dest := plain[len(plain)-1]
	var out [][2]string
	for _, d := range dirs {
		out = append(out, [2]string{dest, join(dest, d)})
	}
	return out
}

// join gives the path t taken from the folder dir ("" for the call's folder); an absolute t stays as it is.
func join(dir, t string) string {
	if path.IsAbs(t) {
		return path.Clean(t)
	}
	return path.Join(dir, t)
}

// sed gives the files the scripts of a sed command write (the w and W commands, the w flag of s), and why the guard
// cannot read them ("" when it can): a script file (-f), or a command that runs a program (e, the e flag of s).
// --sandbox refuses those commands.
func sed(args []string) (files []string, unread string) {
	var scripts, plain []string
	file, sandbox := false, false
	words(args, func(a string, next func() string) {
		name, v, inline := strings.Cut(a, "=")
		switch {
		case a == "--sandbox":
			sandbox = true
		case name == "--expression" && inline:
			scripts = append(scripts, v)
		case name == "--expression":
			scripts = append(scripts, next())
		case name == "--file":
			file = true
		case name == "--line-length" && !inline:
			next()
		case len(a) > 1 && a[0] == '-' && a[1] != '-':
			short(a, "efl", next, func(c byte, v string) {
				switch c {
				case 'e':
					scripts = append(scripts, v)
				case 'f':
					file = true
				}
			})
		case !strings.HasPrefix(a, "-") || a == "-":
			plain = append(plain, a)
		}
	})
	switch {
	case sandbox:
		return nil, ""
	case file:
		return nil, "sed -f, the guard cannot read the script"
	case len(scripts) == 0 && len(plain) > 0:
		scripts = plain[:1]
	}
	for _, sc := range scripts {
		f, runs := sedScript(sc)
		if runs {
			unread = "sed e, the guard cannot see what the command it runs writes"
		}
		for _, w := range f {
			if !quiet(w) {
				files = append(files, w)
			}
		}
	}
	return files, unread
}

// sedScript reads a sed script (GNU sed): the files its w and W commands and the w flag of s write, and whether a
// command runs a program (e, the e flag of s). A file name, a label and the text of a, i and c go to the end of
// the line.
func sedScript(sc string) (files []string, runs bool) {
	rs := []rune(sc)
	i := 0
	more := func() bool { return i < len(rs) }
	space := func() {
		for more() && (rs[i] == ' ' || rs[i] == '\t') {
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
	digits := func() {
		for more() && strings.ContainsRune("0123456789", rs[i]) {
			i++
		}
	}
	address := func() {
		space()
		switch {
		case !more():
		case rs[i] == '$':
			i++
		case rs[i] >= '0' && rs[i] <= '9' || rs[i] == '+' || rs[i] == '~':
			i++
			digits()
			if more() && rs[i] == '~' {
				i++
				digits()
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
			for more() && (rs[i] == 'I' || rs[i] == 'M') {
				i++
			}
		}
	}
	for more() {
		for more() && strings.ContainsRune(" \t\n;", rs[i]) {
			i++
		}
		address()
		if space(); more() && rs[i] == ',' {
			i++
			address()
		}
		if space(); more() && rs[i] == '!' {
			i++
			space()
		}
		if !more() {
			break
		}
		c := rs[i]
		i++
		switch c {
		case 'q', 'Q', 'l', 'L':
			space()
			digits()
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
			space()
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
					space()
					files = append(files, line())
				}
			}
		}
	}
	return files, runs
}
