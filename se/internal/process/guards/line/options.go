package line

import (
	"slices"
	"strings"
	"sync"
)

// The option grammar of the programs the guard reads: one table, read by one option reader. Each program names the
// letters of its short options that take a value and its long options that take one; the reader splits a command's
// arguments into its options (with their values) and its plain words.

// grammar is how a program takes its options.
type grammar struct {
	short    string // the letters of the short options that take a value: the rest of the word, or the next word
	optional string // the letters that take a value only in their own word (sed -i.bak)
	long     string // the long options that take a value: after "=", or in the next word
	starts   bool   // a long option may be written as a start of its name (sort --out)
	stops    bool   // the options end at the first plain word: what follows are words of the script or of the files (perl)
	prefix   bool   // the program runs the rest of the line (env, sudo, xargs): the guard strips it
}

// grammars gives the grammar of each program the guard reads options of (C04 error 3; E6: -C, -d, -o, -t, sed -i).
var grammars = sync.OnceValue(func() map[string]grammar {
	const run = "unset chdir split-string signal kill-after adjustment user group max-args max-lines max-procs " +
		"delimiter arg-file eof replace output"
	const writer = "suffix target-directory group mode owner rsh filter exclude include temp-dir expression file " +
		"line-length size reference iterations random-source"
	awk := grammar{short: "eEfFilv", long: "source exec file field-separator include load assign", stops: true}
	vim := grammar{short: "cSuiTwW", long: "cmd listen server"}
	return map[string]grammar{
		"env": {short: "uCS", long: run, prefix: true}, "timeout": {short: "sk", long: run, prefix: true},
		"nohup": {long: run, prefix: true}, "setsid": {long: run, prefix: true}, "nice": {short: "n", long: run, prefix: true},
		"exec": {short: "a", long: run, prefix: true}, "command": {long: run, prefix: true},
		"builtin": {long: run, prefix: true}, "time": {short: "fo", long: run, prefix: true},
		"sudo": {short: "ugCDhprtU", long: run, prefix: true}, "doas": {short: "uC", long: run, prefix: true},
		"xargs": {short: "IndLPsaE", long: run, prefix: true}, "stdbuf": {short: "ioe", long: run, prefix: true},

		"cp": {short: "St", long: writer}, "mv": {short: "St", long: writer}, "ln": {short: "St", long: writer},
		"install": {short: "gmoSt", long: writer}, "rsync": {short: "efBMT", long: writer + " link-dest"},
		"tee": {long: writer}, "dd": {long: writer}, "truncate": {short: "sr", long: writer},
		"rm": {long: writer}, "shred": {short: "ns", long: writer}, "touch": {short: "drt", long: writer},
		"mkdir": {short: "m", long: writer}, "rmdir": {long: writer}, "chmod": {long: writer},
		"chown": {long: writer}, "chgrp": {long: writer},
		"sed": {short: "efl", optional: "i", long: "expression file line-length"},

		// the programs that change the files they name
		"perl": {short: "eEI", optional: "iMmFxCDd", stops: true}, "ruby": {short: "eIrCE", optional: "iFKWxT", stops: true},
		"awk": awk, "gawk": awk, "mawk": awk, "nawk": awk, "sponge": {},
		"patch": {short: "iodprBDFVYzg", long: "input output directory strip reject-file prefix ifdef fuzz version-control basename-prefix suffix get read-only"},
		"ed":    {short: "p", long: "prompt"}, "ex": vim, "vi": vim, "vim": vim, "nvim": vim,
		"yq": {short: "opI", long: "output-format input-format indent from-file expression"}, "dos2unix": {short: "cD", long: "convmode display-enc"},
		"unix2dos": {short: "cD", long: "convmode display-enc"},

		"curl": {short: "AbcCdDeEFHKmoPQrTtuUwxXyYz", long: "output output-dir dump-header cookie-jar trace " +
			"trace-ascii stderr libcurl etag-save url data data-raw data-binary data-urlencode data-ascii json header " +
			"user-agent referer cookie user request form form-string config max-time connect-timeout proxy " +
			"upload-file write-out range retry retry-delay retry-max-time cert key cacert capath limit-rate resolve " +
			"connect-to oauth2-bearer interface proxy-user continue-at ftp-port quote speed-limit speed-time " +
			"time-cond telnet-option max-filesize max-redirs ciphers aws-sigv4 netrc-file unix-socket dns-servers " +
			"local-port"},
		"wget": {short: "OoaPeiBtTwUlARDIXQ", long: "output-document output-file append-output directory-prefix " +
			"execute input-file base tries timeout wait user-agent level accept reject domains include-directories " +
			"exclude-directories quota header user password post-data post-file body-data body-file referer " +
			"load-cookies save-cookies"},
		"tar": {short: "fCbTXgKNVHLFI", long: "file directory blocking-factor files-from exclude-from " +
			"listed-incremental starting-file newer after-date label format tape-length info-script " +
			"use-compress-program owner group mode mtime"},
		"unzip": {short: "d"},
		"sort":  {short: "oktST", long: "output key field-separator buffer-size temporary-directory", starts: true},
		"uniq":  {short: "fsw", long: "skip-fields skip-chars check-chars", starts: true},
	}
})

// opt is one option as a command gives it: its name (a letter, or a long name without the dashes) and its value.
type opt struct{ name, value string }

// command is the arguments of a command read by its grammar: its options in order, its plain words, and whether
// "--" ended the options.
type command struct {
	opts   []opt
	plain  []string
	dashed bool
}

// option reads the option word at the start of args: the options it holds (each letter of a cluster of short
// options apart) and the number of words it takes; 0 when args[0] is no option ("-" and "--" are none).
func (g grammar) option(args []string) (opts []opt, n int) {
	a := args[0]
	next := func() (string, int) {
		if len(args) > 1 {
			return args[1], 2
		}
		return "", 1
	}
	switch {
	case a == "-" || a == "--" || !strings.HasPrefix(a, "-"):
		return nil, 0
	case strings.HasPrefix(a, "--"):
		name, v, inline := strings.Cut(a[2:], "=")
		name, n = g.full(name), 1
		if !inline && oneOf(g.long, name) {
			v, n = next()
		}
		return []opt{{name, v}}, n
	}
	for j := 1; j < len(a); j++ {
		c := a[j : j+1]
		switch {
		case strings.Contains(g.optional, c):
			return append(opts, opt{c, a[j+1:]}), 1
		case !strings.Contains(g.short, c):
			opts = append(opts, opt{c, ""})
		case j+1 < len(a):
			return append(opts, opt{c, a[j+1:]}), 1
		default:
			v, n := next()
			return append(opts, opt{c, v}), n
		}
	}
	return opts, 1
}

// full gives the long option a start of its name stands for, where the program takes starts; else the name.
func (g grammar) full(name string) string {
	if !g.starts {
		return name
	}
	for _, l := range strings.Fields(g.long) {
		if strings.HasPrefix(l, name) {
			return l
		}
	}
	return name
}

// read splits the arguments of a command (its program left out) into its options and its plain words.
func (g grammar) read(args []string) command {
	var c command
	for i := 0; i < len(args); i++ {
		if args[i] == "--" {
			c.plain, c.dashed = append(c.plain, args[i+1:]...), true
			break
		}
		opts, n := g.option(args[i:])
		if n == 0 {
			if g.stops {
				c.plain = append(c.plain, args[i:]...)
				break
			}
			c.plain = append(c.plain, args[i])
			continue
		}
		c.opts = append(c.opts, opts...)
		i += n - 1
	}
	return c
}

// has says whether the command gives one of the options.
func (c command) has(names ...string) bool {
	return slices.ContainsFunc(c.opts, func(o opt) bool { return slices.Contains(names, o.name) })
}

// values gives the values of the options of the names, in their order.
func (c command) values(names ...string) []string {
	var out []string
	for _, o := range c.opts {
		if slices.Contains(names, o.name) {
			out = append(out, o.value)
		}
	}
	return out
}

// last gives the value of the last of the options of the names, "" for none.
func (c command) last(names ...string) string {
	vs := c.values(names...)
	if len(vs) == 0 {
		return ""
	}
	return vs[len(vs)-1]
}

// oneOf says whether w is one of the words.
func oneOf(words, w string) bool {
	for x := range strings.FieldsSeq(words) {
		if x == w {
			return true
		}
	}
	return false
}
