// Probe: one event shape from two harness transcripts; step times, repeats; and a private check on notes.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Event struct {
	Session, Tool, Cmd string
	Start, End         time.Time
	OK                 bool
	Usage              string
}

func ts(s string) time.Time { t, _ := time.Parse(time.RFC3339Nano, s); return t }

// adapter 1: Claude Code JSONL
func claude(path string) (ev []Event) {
	open := map[string]*Event{}
	f, _ := os.Open(path)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var r struct {
			Type, Timestamp string
			Message         struct {
				Content json.RawMessage
				Usage   map[string]any
			}
		}
		if json.Unmarshal(sc.Bytes(), &r) != nil {
			continue
		}
		var parts []map[string]any
		json.Unmarshal(r.Message.Content, &parts)
		for _, p := range parts {
			switch p["type"] {
			case "tool_use":
				in, _ := p["input"].(map[string]any)
				cmd, _ := in["command"].(string)
				if cmd == "" {
					cmd, _ = in["file_path"].(string)
				}
				e := &Event{Session: path, Tool: p["name"].(string), Cmd: cmd, Start: ts(r.Timestamp)}
				open[p["id"].(string)] = e
			case "tool_result":
				if e := open[p["tool_use_id"].(string)]; e != nil {
					e.End = ts(r.Timestamp)
					isErr, _ := p["is_error"].(bool)
					e.OK = !isErr
					ev = append(ev, *e)
				}
			}
		}
	}
	return
}

// adapter 2: Copilot CLI events.jsonl
func copilot(path string) (ev []Event) {
	open := map[string]*Event{}
	f, _ := os.Open(path)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r struct {
			Type, Timestamp string
			Data            map[string]any
			Usage           map[string]any
		}
		if json.Unmarshal(sc.Bytes(), &r) != nil {
			continue
		}
		switch r.Type {
		case "tool.execution_start":
			a, _ := json.Marshal(r.Data["arguments"])
			open[r.Data["toolCallId"].(string)] = &Event{Session: path, Tool: r.Data["toolName"].(string), Cmd: string(a), Start: ts(r.Timestamp)}
		case "tool.execution_complete":
			if e := open[r.Data["toolCallId"].(string)]; e != nil {
				e.End = ts(r.Timestamp)
				e.OK, _ = r.Data["success"].(bool)
				ev = append(ev, *e)
			}
		case "result":
			u, _ := json.Marshal(r.Usage)
			ev = append(ev, Event{Session: path, Tool: "(session usage)", Usage: string(u), OK: true})
		}
	}
	return
}

var private = []*regexp.Regexp{
	regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`),                        // e-mail
	regexp.MustCompile(`(?i)(/home|/Users|C:\\Users)[/\\][^/\\\s]+`),     // home folder with a user name
	regexp.MustCompile(`\b(ghp_[A-Za-z0-9]{20,}|sk-[A-Za-z0-9-]{20,})\b`), // tokens
}

func scrub(s string) (string, int) {
	n := 0
	for _, re := range private {
		s = re.ReplaceAllStringFunc(s, func(string) string { n++; return "[private]" })
	}
	return s, n
}

func main() {
	var all []Event
	for _, p := range os.Args[1:] {
		if strings.Contains(p, "copilot") {
			all = append(all, copilot(p)...)
		} else {
			all = append(all, claude(p)...)
		}
	}
	fmt.Println("events:", len(all))
	per := map[string]time.Duration{}
	fails := map[string]int{}
	for _, e := range all {
		if !e.End.IsZero() {
			per[e.Tool] += e.End.Sub(e.Start)
		}
		if !e.OK {
			fails[e.Tool+" "+e.Cmd]++
		}
		if e.Usage != "" {
			fmt.Println("usage record:", e.Session[strings.LastIndex(e.Session, "/")+1:], e.Usage)
		}
	}
	fmt.Println("time per tool:", per)
	fmt.Println("failed calls:", fails)
	// repeated command bigrams within and across sessions
	gram := map[string]int{}
	bySess := map[string][]string{}
	for _, e := range all {
		if e.Cmd != "" {
			bySess[e.Session] = append(bySess[e.Session], e.Tool+":"+e.Cmd)
		}
	}
	for _, seq := range bySess {
		for i := 0; i+1 < len(seq); i++ {
			gram[seq[i]+"  ->  "+seq[i+1]]++
		}
		for _, c := range seq {
			gram[c]++
		}
	}
	var keys []string
	for k, v := range gram {
		if v >= 2 {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("repeated x%d: %s\n", gram[k], k)
	}
	note := "2026-12-12T10:00Z tests slow in /home/alice/se; ask bob@example.com; token ghp_abcdefghijklmnopqrstuvwx12"
	out, n := scrub(note)
	fmt.Printf("private check: %d hits -> %s\n", n, out)
}
