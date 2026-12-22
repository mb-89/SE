package retro

import (
	"cmp"
	"encoding/json"
	"path"
	"regexp"
	"slices"
	"strings"
)

// The sequence miner (E9, F23): each tool call of a transcript is normalized to its verb, and sequences of 3 to 5
// verbs that repeat are counted.
const (
	shortest = 3
	longest  = 5
	repeated = 2 // a sequence seen this often is a repeated sequence
)

// Sequence is a repeated sequence of verbs and the number of times it was seen.
type Sequence struct {
	Verbs []string
	Count int
}

// verb normalizes a tool call (E9) and gives what the person reads. The verb is the tool; an MCP tool is its own
// name; a shell line is the program that takes its time with its first argument, paths masked: "go vet",
// "python3 <path>". The text is that one command in full, or a file tool's file.
func verb(tool string, input json.RawMessage) (name, text string) {
	if t, ok := strings.CutPrefix(tool, "mcp__"); ok {
		t = t[strings.LastIndex(t, "__")+2:]
		return t, t
	}
	var in struct {
		Command string `json:"command"`
		Path    string `json:"file_path"`
	}
	_ = json.Unmarshal(input, &in)
	switch {
	case tool != "Bash" && in.Path != "":
		return tool, tool + " " + path.Base(in.Path)
	case tool != "Bash":
		return tool, tool
	}
	var quick, slow [2]string // the first of each kind, as verb and text
	for _, part := range simple(in.Command) {
		w := program(part)
		if len(w) == 0 || slices.Contains(silent(), w[0]) {
			continue
		}
		w[0] = path.Base(strings.ReplaceAll(w[0], "\\", "/"))
		text := strings.Join(strings.Fields(strings.Join(w, " ")), " ")
		to, v := &slow, w[0]
		switch {
		case slices.Contains(quickPrograms(), w[0]):
			to = &quick
		case len(w) == 1 || strings.HasPrefix(w[1], "-"):
		case slices.Contains([]string{"test", "build", "install", "run"}, w[1]): // it takes the time of its line
			return w[0] + " " + w[1], text
		case strings.ContainsAny(w[1], "/~$*.<> '\""):
			v += " <path>"
		default:
			v += " " + w[1]
		}
		if to[0] == "" {
			*to = [2]string{v, text}
		}
	}
	for _, x := range [][2]string{slow, quick} {
		if x[0] != "" {
			return x[0], x[1]
		}
	}
	return "shell", "shell"
}

// silent are the words of a shell line that do no work of their own.
func silent() []string {
	return []string{"cd", "set", "export", "echo", "printf", "true", "false", "for", "while", "case", "esac", "done", "fi", "wait", "exit"}
}

// quickPrograms are the programs that read or move text at once. A shell line that also runs another program is named
// by the other one: it takes the time.
func quickPrograms() []string {
	return []string{"cat", "sed", "grep", "rg", "head", "tail", "ls", "wc", "awk", "cut", "sort", "uniq", "tr", "find", "xargs", "which",
		"cp", "mv", "rm", "mkdir", "touch", "chmod", "test", "[", "diff", "tee", "date", "pwd", "gofmt", "jq", "sleep"}
}

var heredoc = regexp.MustCompile(`<<-?\s*["']?([A-Za-z_][A-Za-z0-9_]*)["']?`)

// noDocuments gives a shell text without the bodies of its here-documents.
func noDocuments(text string) string {
	var out []string
	end := ""
	for _, l := range strings.Split(text, "\n") {
		if end != "" {
			if strings.TrimSpace(l) == end {
				end = ""
			}
			continue
		}
		out = append(out, l)
		if m := heredoc.FindStringSubmatch(l); m != nil {
			end = m[1]
		}
	}
	return strings.Join(out, "\n")
}

// simple gives the simple commands of a shell text as their words, in order. It keeps quoted text together and
// drops redirections. It only names what ran: it expands nothing.
func simple(text string) [][]string {
	var out [][]string
	var cur []string
	word, has, quote, drop := "", false, rune(0), false // drop: the next word is the target of a redirection
	end := func() {
		if has && !drop {
			cur = append(cur, word)
		}
		if has {
			drop = false
		}
		word, has = "", false
	}
	rs := []rune(noDocuments(text))
	for i := 0; i < len(rs); i++ {
		switch r := rs[i]; {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			word += string(r)
		case r == '\'' || r == '"':
			quote, has = r, true
		case r == '\\' && i+1 < len(rs):
			i++
			word, has = word+string(rs[i]), true
		case r == '<' || r == '>':
			if strings.Trim(word, "0123456789") == "" { // the file number of 2>
				word, has = "", false
			}
			end()
			drop = true
			for i+1 < len(rs) && strings.ContainsRune("<>&", rs[i+1]) {
				i++
			}
		case strings.ContainsRune(";|&\n()", r):
			end()
			drop = false
			if len(cur) > 0 {
				out, cur = append(out, cur), nil
			}
		case r == ' ' || r == '\t':
			end()
		default:
			word, has = word+string(r), true
		}
	}
	end()
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

// program drops what stands before the program of a simple command: assignments, keywords and wrappers.
func program(w []string) []string {
	for len(w) > 0 {
		switch {
		case strings.HasPrefix(w[0], "#"):
			return nil
		case assignment(w[0]), slices.Contains([]string{"do", "then", "else", "if", "!", "time", "sudo", "nohup", "{", "}"}, w[0]):
			w = w[1:]
		case w[0] == "timeout" && len(w) > 2:
			w = w[2:]
		default:
			return w
		}
	}
	return nil
}

// assignment says whether a shell word is a variable assignment (NAME=value).
func assignment(w string) bool {
	name, _, ok := strings.Cut(w, "=")
	if !ok || name == "" {
		return false
	}
	for i, r := range name {
		if !(r == '_' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || i > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// mine gives the repeated sequences of the chats' verbs, the most frequent first, then the longest. A sequence is
// counted within a chat, each place it starts; one verb repeated is no sequence; a sequence that is part of a
// longer repeated one seen as often is left out (the longer one says it).
func mine(chats [][]string) []Sequence {
	var found []Sequence
	for n := longest; n >= shortest; n-- {
		counts := map[string]int{}
		var order []string
		for _, verbs := range chats {
			for i := 0; i+n <= len(verbs); i++ {
				k := strings.Join(verbs[i:i+n], "\x00")
				if counts[k] == 0 {
					order = append(order, k)
				}
				counts[k]++
			}
		}
		for _, k := range order {
			g := strings.Split(k, "\x00")
			if counts[k] < repeated || len(slices.Compact(slices.Sorted(slices.Values(g)))) == 1 {
				continue
			}
			if !slices.ContainsFunc(found, func(f Sequence) bool { return counts[k] <= f.Count && part(g, f.Verbs) }) {
				found = append(found, Sequence{g, counts[k]})
			}
		}
	}
	slices.SortStableFunc(found, func(a, b Sequence) int { return cmp.Or(b.Count-a.Count, len(b.Verbs)-len(a.Verbs)) })
	return found
}

// part says whether g is a run of verbs inside f.
func part(g, f []string) bool {
	for i := 0; i+len(g) <= len(f); i++ {
		if slices.Equal(g, f[i:i+len(g)]) {
			return true
		}
	}
	return false
}
