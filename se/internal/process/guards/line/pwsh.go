package line

import (
	"path"
	"regexp"
	"strings"

	"se/internal/process/guards/shell"
)

// FromPwsh gives a line of PowerShell as bash would have it, as far as the folders that it works in and the files that it writes
// go: slashes for backslashes, a backslash for the backtick, ${NAME} for $env:NAME, name= for $name =, cd for Set-Location, and
// the name of each cmdlet that writes files for its aliases (cmdlet). The rest stays.
func FromPwsh(s string) string {
	s = strings.NewReplacer(`\`, "/", "`", `\`).Replace(s)
	for _, m := range pwshSet.FindAllStringSubmatch(s, -1) { // a variable has the same value in any case
		s = regexp.MustCompile(`(?i)\$`+m[2]+`\b`).ReplaceAllLiteralString(s, "$"+m[2])
	}
	s = pwshSet.ReplaceAllStringFunc(s, func(w string) string {
		m := pwshSet.FindStringSubmatch(w)
		if m[3] == "" { // the output of a command: the command itself is what counts
			return m[1]
		}
		return m[1] + m[2] + "=" + m[3]
	})
	s = pwshEnv.ReplaceAllString(s, "$${$1$2}")
	s = pwshAlias.ReplaceAllStringFunc(s, func(w string) string {
		m := pwshAlias.FindStringSubmatch(w)
		return m[1] + aliases()[strings.ToLower(m[2])] + m[3]
	})
	return pwshMoves.ReplaceAllStringFunc(s, func(w string) string {
		m := pwshMoves.FindStringSubmatch(w)
		word := map[string]string{"push-location": "pushd", "pushd": "pushd", "pop-location": "popd", "popd": "popd"}[strings.ToLower(m[2])]
		if word == "" {
			word = "cd"
		}
		rest := pwshPath.ReplaceAllString(pwshCommon.ReplaceAllString(m[3], ""), " ")
		if word == "pushd" && strings.TrimSpace(rest) == "" { // PowerShell keeps the folder and stays there
			rest = " ." + rest
		}
		return m[1] + word + rest
	})
}

var (
	pwshEnv   = regexp.MustCompile(`(?i)\$env:(\w+)|\$\{env:(\w+)\}`)
	pwshSet   = regexp.MustCompile(`(^|[\s;&|({])\$(\w+)[ \t]*=[ \t]*("[^"]*"|'[^']*'|)`)
	pwshMoves = regexp.MustCompile(`(?i)(^|[\s;&|({])(set-location|push-location|pop-location|sl|chdir|cd|pushd|popd)\b([^;&|\n(){}]*)`)
	pwshPath  = regexp.MustCompile(`(?i)\s-(?:path|literalpath)(?::\s*|\s+)`)
	// pwshCommon are the options of a cmdlet that name no path: with a value, and alone.
	pwshCommon = regexp.MustCompile(`(?i)\s-(?:(?:erroraction|ea|warningaction|wa|informationaction|infa|errorvariable|ev|outvariable|ov|stackname)(?::\s*|\s+)[^\s;]+|passthru|verbose|debug)\b`)
	// pwshAlias is an alias at the start of a command.
	pwshAlias = regexp.MustCompile(`(?i)((?:^|[;&|({\n])[ \t]*)(cpi|copy|cp|mi|move|mv|rni|ren|ri|del|erase|rd|rmdir|rm|ni|md|mkdir|sc|ac|clc|tee|iwr|irm)([ \t]|$)`)
)

// aliases gives the cmdlet of each alias that writes files.
func aliases() map[string]string {
	out := map[string]string{}
	for cmdlet, names := range map[string]string{"copy-item": "cpi copy cp", "move-item": "mi move mv", "rename-item": "rni ren",
		"remove-item": "ri del erase rd rmdir rm", "new-item": "ni md mkdir", "set-content": "sc", "add-content": "ac", "clear-content": "clc",
		"tee-object": "tee", "invoke-webrequest": "iwr", "invoke-restmethod": "irm"} {
		for _, n := range strings.Fields(names) {
			out[n] = cmdlet
		}
	}
	return out
}

// cmdlet gives what a cmdlet of PowerShell does to files; ok is false for a command that is none of those that write.
func cmdlet(prog string, args []string) (ef effect, ok bool) {
	plain, opts := cmdletArgs(args)
	named := func(names ...string) []string { // PowerShell takes a start of a name, such as -Dest
		var out []string
		for _, o := range opts {
			for _, n := range names {
				if strings.HasPrefix(n, o[0]) && (len(o[0]) > 1 || n == "path") {
					out = append(out, o[1])
					break
				}
			}
		}
		return out
	}
	from := named("path", "literalpath", "filepath", "pspath")
	first := func() []string {
		if len(from) == 0 && len(plain) > 0 {
			from, plain = plain[:1], plain[1:]
		}
		return from
	}
	switch prog {
	case "set-content", "add-content", "clear-content", "out-file", "tee-object", "export-csv", "export-clixml", "start-transcript":
		ef.writes = first()
	case "remove-item":
		ef.writes = append(from, plain...)
		ef.gone = ef.writes
		ef.trees = folders(nil, false, ef.writes...)
	case "copy-item", "move-item", "rename-item":
		first()
		dest := append(named("destination", "newname"), plain...)
		if len(dest) == 0 {
			dest = []string{"."}
		}
		for _, d := range dest[:1] {
			if prog == "rename-item" && len(from) > 0 && !strings.Contains(d, "/") {
				d = path.Join(path.Dir(from[0]), d)
			}
			ef.writes = append(ef.writes, d)
			for _, s := range from { // the destination can be a folder
				if prog != "rename-item" && (strings.HasSuffix(d, "/") || path.Clean(d) == "." || strings.HasSuffix("/"+path.Clean(d), "/.se/sessions")) {
					ef.writes = append(ef.writes, path.Join(d, path.Base(s)))
				}
			}
		}
		if prog != "copy-item" {
			ef.writes, ef.trees, ef.gone = append(ef.writes, from...), folders(nil, false, from...), from
		}
	case "new-item":
		at := first()
		if names := named("name"); len(names) > 0 {
			if len(at) == 0 {
				at = []string{"."}
			}
			at = []string{path.Join(at[0], names[0])}
		}
		ef.writes = at
		kind := strings.ToLower(strings.Join(named("itemtype", "type"), ""))
		if to := named("target", "value"); len(at) > 0 && len(to) > 0 && (strings.HasSuffix(kind, "link") || kind == "junction") {
			ef.links = [][2]string{{at[0], to[0]}}
		}
	case "invoke-webrequest", "invoke-restmethod":
		ef.writes = named("outfile")
	default:
		return ef, false
	}
	return ef, true
}

// cmdletSwitches are the options with no value.
const cmdletSwitches = "force append recurse nonewline passthru noclobber confirm whatif verbose debug notypeinformation container asbytestream usebasicparsing"

// cmdletArgs parts the arguments of a cmdlet: those with no name, and the options with their values. A list a, b is its members.
func cmdletArgs(args []string) (plain []string, opts [][2]string) {
	name := ""
	for _, a := range args {
		if n, ok := strings.CutPrefix(a, "-"); ok && n != "" && !strings.Contains(n, "/") {
			n, v, has := strings.Cut(strings.ToLower(n), ":")
			switch {
			case has && v != "":
				opts = append(opts, [2]string{n, a[len(n)+2:]})
			case oneOf(cmdletSwitches, n):
			default:
				name = n
				continue
			}
			name = ""
			continue
		}
		for _, v := range strings.Split(a, ",") {
			if v == "" {
				continue
			}
			if name != "" {
				opts = append(opts, [2]string{name, v})
			} else {
				plain = append(plain, v)
			}
		}
		if !strings.HasSuffix(a, ",") {
			name = ""
		}
	}
	return plain, opts
}

// program gives the name of the program that a word starts, on any system: git for git.exe and C:/Git/bin/git.exe.
func program(w string) string { return shell.Program(w) }
