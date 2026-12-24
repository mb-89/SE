package shell

import (
	"slices"
	"strings"
)

// The option grammar of the programs the sentinel reads: one table, read by one option reader. Each program names the
// letters of its short options that take a value and its long options that take one; the reader splits a command's
// arguments into its options (with their values) and its plain words.

// Grammar is how a program takes its options.
type Grammar struct {
	Short    string // the letters of the short options that take a value: the rest of the word, or the next word
	Optional string // the letters that take a value only in their own word (sed -i.bak)
	Long     string // the long options that take a value: after "=", or in the next word
	Starts   bool   // a long option may be written as a start of its name (sort --out)
	Single   bool   // a word holds one short option, and its value with "=" or without (gh -R=o/r)
	Prefix   bool   // the program runs the rest of the line (env, sudo, xargs): the sentinel strips it
}

// Grammars gives the grammar of each program the sentinel reads options of (C04 error 3; E6: -C, -d, -o, -t, sed -i).
func Grammars() map[string]Grammar {
	const run = "unset chdir split-string signal kill-after adjustment user group max-args max-lines max-procs " +
		"delimiter arg-file eof replace output"
	const writer = "suffix target-directory group mode owner rsh filter exclude include temp-dir expression file " +
		"line-length size reference iterations random-source"
	return map[string]Grammar{
		"env": {Short: "uCS", Long: run, Prefix: true}, "timeout": {Short: "sk", Long: run, Prefix: true},
		"nohup": {Long: run, Prefix: true}, "setsid": {Long: run, Prefix: true}, "nice": {Short: "n", Long: run, Prefix: true},
		"exec": {Short: "a", Long: run, Prefix: true}, "command": {Long: run, Prefix: true},
		"builtin": {Long: run, Prefix: true}, "time": {Short: "fo", Long: run, Prefix: true},
		"sudo": {Short: "ugCDhprtU", Long: run, Prefix: true}, "doas": {Short: "uC", Long: run, Prefix: true},
		"xargs": {Short: "IndLPsaE", Long: run, Prefix: true}, "stdbuf": {Short: "ioe", Long: run, Prefix: true},
		"wsl": {Short: "deu", Long: run + " distribution exec"}, // the rules alone look behind it (stripVars)

		"cp": {Short: "St", Long: writer}, "mv": {Short: "St", Long: writer}, "ln": {Short: "St", Long: writer},
		"install": {Short: "gmoSt", Long: writer}, "rsync": {Short: "efBMT", Long: writer + " link-dest"},
		"tee": {Long: writer}, "dd": {Long: writer}, "truncate": {Short: "sr", Long: writer},
		"rm": {Long: writer}, "shred": {Short: "ns", Long: writer}, "touch": {Short: "drt", Long: writer},
		"mkdir": {Short: "m", Long: writer}, "rmdir": {Long: writer}, "chmod": {Long: writer},
		"chown": {Long: writer}, "chgrp": {Long: writer},
		"sed": {Short: "efl", Optional: "i", Long: "expression file line-length"},

		"curl": {Short: "AbcCdDeEFHKmoPQrTtuUwxXyYz", Long: "output output-dir dump-header cookie-jar trace " +
			"trace-ascii stderr libcurl etag-save url data data-raw data-binary data-urlencode data-ascii json header " +
			"user-agent referer cookie user request form form-string config max-time connect-timeout proxy " +
			"upload-file write-out range retry retry-delay retry-max-time cert key cacert capath limit-rate resolve " +
			"connect-to oauth2-bearer interface proxy-user continue-at ftp-port quote speed-limit speed-time " +
			"time-cond telnet-option max-filesize max-redirs ciphers aws-sigv4 netrc-file unix-socket dns-servers " +
			"local-port"},
		"wget": {Short: "OoaPeiBtTwUlARDIXQ", Long: "output-document output-file append-output directory-prefix " +
			"execute input-file base tries timeout wait user-agent level accept reject domains include-directories " +
			"exclude-directories quota header user password post-data post-file body-data body-file referer " +
			"load-cookies save-cookies"},
		"tar": {Short: "fCbTXgKNVHLFI", Long: "file directory blocking-factor files-from exclude-from " +
			"listed-incremental starting-file newer after-date label format tape-length info-script " +
			"use-compress-program owner group mode mtime"},
		"unzip": {Short: "d"},
		"sort":  {Short: "oktST", Long: "output key field-separator buffer-size temporary-directory", Starts: true},
		"uniq":  {Short: "fsw", Long: "skip-fields skip-chars check-chars", Starts: true},
	}
}

// Opt is one option as a command gives it: its name (a letter, or a long name without the dashes) and its value.
type Opt struct{ Name, Value string }

// Word is the name of a plain word among the options of a Single program: gh gist sends its words and its options in their order.
const Word = " "

// Command is the arguments of a command read by its grammar: its options in order, its plain words, and whether
// "--" ended the options.
type Command struct {
	Opts   []Opt
	Plain  []string
	Dashed bool
}

// Option reads the option word at the start of args: the options it holds (each letter of a cluster of short
// options apart) and the number of words it takes; 0 when args[0] is no Option ("-" and "--" are none).
func (g Grammar) Option(args []string) (opts []Opt, n int) {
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
		if !inline && OneOf(g.Long, name) {
			v, n = next()
		}
		return []Opt{{name, v}}, n
	}
	for j := 1; j < len(a); j++ {
		c := a[j : j+1]
		switch {
		case strings.Contains(g.Optional, c):
			return append(opts, Opt{c, a[j+1:]}), 1
		case j+1 < len(a) && g.Single:
			return []Opt{{c, strings.TrimPrefix(a[j+1:], "=")}}, 1
		case !strings.Contains(g.Short, c):
			opts = append(opts, Opt{c, ""})
		case j+1 < len(a):
			return append(opts, Opt{c, a[j+1:]}), 1
		default:
			v, n := next()
			return append(opts, Opt{c, v}), n
		}
	}
	return opts, 1
}

// full gives the long option a start of its name stands for, where the program takes starts; else the name.
func (g Grammar) full(name string) string {
	if !g.Starts {
		return name
	}
	for _, l := range strings.Fields(g.Long) {
		if strings.HasPrefix(l, name) {
			return l
		}
	}
	return name
}

// Read splits the arguments of a command (its program left out) into its options and its plain words.
func (g Grammar) Read(args []string) Command {
	var c Command
	for i := 0; i < len(args); i++ {
		if args[i] == "--" && g.Single { // what stands behind it is judged all the same
			continue
		} else if args[i] == "--" {
			c.Plain, c.Dashed = append(c.Plain, args[i+1:]...), true
			break
		}
		opts, n := g.Option(args[i:])
		if n == 0 {
			c.Plain = append(c.Plain, args[i])
			if g.Single {
				c.Opts = append(c.Opts, Opt{Word, args[i]})
			}
			continue
		}
		c.Opts = append(c.Opts, opts...)
		i += n - 1
	}
	return c
}

// Has says whether the command gives one of the options.
func (c Command) Has(names ...string) bool {
	return slices.ContainsFunc(c.Opts, func(o Opt) bool { return slices.Contains(names, o.Name) })
}

// Values gives the values of the options of the names, in their order.
func (c Command) Values(names ...string) []string {
	var out []string
	for _, o := range c.Opts {
		if slices.Contains(names, o.Name) {
			out = append(out, o.Value)
		}
	}
	return out
}

// Last gives the value of the last of the options of the names, "" for none.
func (c Command) Last(names ...string) string {
	vs := c.Values(names...)
	if len(vs) == 0 {
		return ""
	}
	return vs[len(vs)-1]
}

// OneOf says whether w is one of the words.
func OneOf(words, w string) bool { return slices.Contains(strings.Fields(words), w) }
