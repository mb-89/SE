package main

import (
	"bufio"
	"encoding/json"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// seSteps reads SE's step log (.se/step.log, format step-log/1: step, start, end, commands, "tokens <n>") of a run
// and gives per step its segments, minutes and tokens. The tokens are counted twice: as SE logged them, and from the
// run's transcript (each API message once, by its arrival time inside the step's windows), split as the ledger
// splits them.
func seSteps(stepLog, transcript string) []map[string]any {
	f, err := os.Open(stepLog)
	if err != nil {
		return nil
	}
	defer f.Close()
	type seg struct {
		step       string
		start, end time.Time
		seTokens   int
	}
	var segs []seg
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		fs := strings.Split(sc.Text(), "\t")
		if len(fs) < 3 {
			continue
		}
		s, e1 := time.Parse(time.RFC3339, fs[1])
		e, e2 := time.Parse(time.RFC3339, fs[2])
		if e1 != nil || e2 != nil {
			continue
		}
		g := seg{step: fs[0], start: s, end: e}
		for _, x := range fs[3:] {
			if n, ok := strings.CutPrefix(x, "tokens "); ok {
				g.seTokens, _ = strconv.Atoi(n)
			}
		}
		segs = append(segs, g)
	}
	msgs := messageUsage(transcript)
	type agg struct {
		segments, seTokens        int
		seconds                   float64
		in, cw, cr, out, messages int
	}
	per := map[string]*agg{}
	var order []string
	for _, g := range segs {
		a := per[g.step]
		if a == nil {
			a = &agg{}
			per[g.step] = a
			order = append(order, g.step)
		}
		a.segments++
		a.seTokens += g.seTokens
		a.seconds += g.end.Sub(g.start).Seconds()
		for _, m := range msgs {
			// SE's times have whole seconds: a message counts when it arrived within the segment's seconds.
			if !m.at.Before(g.start) && m.at.Before(g.end.Add(time.Second)) {
				a.in += m.in
				a.cw += m.cw
				a.cr += m.cr
				a.out += m.out
				a.messages++
			}
		}
	}
	var out []map[string]any
	for _, s := range order {
		a := per[s]
		out = append(out, map[string]any{"step": s, "segments": a.segments, "minutes": round3(a.seconds / 60),
			"tokens_se": a.seTokens, "messages": a.messages, "tokens_in": a.in, "tokens_cache_write": a.cw,
			"tokens_cache_read": a.cr, "tokens_out": a.out})
	}
	return out
}

type msgUse struct {
	at              time.Time
	in, cw, cr, out int
}

// messageUsage gives each API message of a transcript once, with its arrival time from the transcript's .times file:
// the usage of its message_start event, with the final counts of its message_delta event.
func messageUsage(transcript string) []msgUse {
	tb, _ := os.ReadFile(transcript + ".times")
	times := strings.Split(strings.TrimSpace(string(tb)), "\n")
	f, err := os.Open(transcript)
	if err != nil {
		return nil
	}
	defer f.Close()
	byID := map[string]*msgUse{}
	var ids []string
	current := map[string]string{} // parent_tool_use_id -> the ID of its open message
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	type usage struct {
		InputTokens              int `json:"input_tokens"`
		OutputTokens             int `json:"output_tokens"`
		CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
		CacheReadInputTokens     int `json:"cache_read_input_tokens"`
	}
	for i := 0; sc.Scan(); i++ {
		var ev struct {
			Type   string `json:"type"`
			Parent string `json:"parent_tool_use_id"`
			Event  struct {
				Type    string `json:"type"`
				Message struct {
					ID    string `json:"id"`
					Usage usage  `json:"usage"`
				} `json:"message"`
				Usage usage `json:"usage"`
			} `json:"event"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil || ev.Type != "stream_event" || i >= len(times) {
			continue
		}
		ms, _ := strconv.ParseInt(times[i], 10, 64)
		switch ev.Event.Type {
		case "message_start":
			id, u := ev.Event.Message.ID, ev.Event.Message.Usage
			if id == "" || byID[id] != nil {
				continue
			}
			byID[id] = &msgUse{at: time.UnixMilli(ms), in: u.InputTokens, cw: u.CacheCreationInputTokens,
				cr: u.CacheReadInputTokens, out: u.OutputTokens}
			ids = append(ids, id)
			current[ev.Parent] = id
		case "message_delta":
			// The delta's usage is the message's final count.
			if m := byID[current[ev.Parent]]; m != nil {
				u := ev.Event.Usage
				m.out = u.OutputTokens
				if u.InputTokens > 0 || u.CacheReadInputTokens > 0 || u.CacheCreationInputTokens > 0 {
					m.in, m.cw, m.cr = u.InputTokens, u.CacheCreationInputTokens, u.CacheReadInputTokens
				}
			}
		}
	}
	var out []msgUse
	for _, id := range ids {
		out = append(out, *byID[id])
	}
	sort.Slice(out, func(i, j int) bool { return out[i].at.Before(out[j].at) })
	return out
}

var (
	checkpointed = regexp.MustCompile(`committed [0-9a-f]+: step (\S+)`)
	stepCall     = regexp.MustCompile(`(^|[;&|(]\s*|\n\s*)se (kickoff|[0-9]+\.[0-9]+[a-z]?|checkpoint)\b`)
)

// transcriptSteps splits a run by SE's checkpoints, as the transcript shows them: a step ends when a tool result says
// "committed <hash>: step <id>"; it starts at the end of the step before, or for the first step at the first call of
// `se <step>`. Before the first step's start is "before steps", after the last checkpoint "after steps". Per part:
// minutes and the tokens of the API messages that arrived in it.
func transcriptSteps(transcript string) []map[string]any {
	tb, _ := os.ReadFile(transcript + ".times")
	times := strings.Split(strings.TrimSpace(string(tb)), "\n")
	f, err := os.Open(transcript)
	if err != nil {
		return nil
	}
	defer f.Close()
	type mark struct {
		at   time.Time
		step string
	}
	var first, startT, endT time.Time
	var ends []mark
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for i := 0; sc.Scan(); i++ {
		if i >= len(times) {
			break
		}
		ms, _ := strconv.ParseInt(times[i], 10, 64)
		at := time.UnixMilli(ms)
		if startT.IsZero() {
			startT = at
		}
		endT = at
		var ev struct {
			Type    string `json:"type"`
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		var blocks []struct {
			Type    string          `json:"type"`
			Input   json.RawMessage `json:"input"`
			Content json.RawMessage `json:"content"`
		}
		if json.Unmarshal(ev.Message.Content, &blocks) != nil {
			continue
		}
		for _, b := range blocks {
			switch {
			case ev.Type == "assistant" && b.Type == "tool_use" && first.IsZero():
				var in struct {
					Command string `json:"command"`
				}
				if json.Unmarshal(b.Input, &in) == nil && stepCall.MatchString(in.Command) {
					first = at
				}
			case ev.Type == "user" && b.Type == "tool_result":
				for _, m := range checkpointed.FindAllStringSubmatch(text(b.Content), -1) {
					ends = append(ends, mark{at, m[1]})
				}
			}
		}
	}
	if startT.IsZero() {
		return nil
	}
	msgs := messageUsage(transcript)
	type part struct {
		name     string
		from, to time.Time
	}
	var parts []part
	from := startT
	if !first.IsZero() && len(ends) > 0 {
		parts = append(parts, part{"before steps", startT, first})
		from = first
	}
	for _, e := range ends {
		parts = append(parts, part{e.step, from, e.at})
		from = e.at
	}
	parts = append(parts, part{"after steps", from, endT.Add(time.Millisecond)})
	var out []map[string]any
	for _, p := range parts {
		var in, cw, cr, o, n int
		for _, m := range msgs {
			if !m.at.Before(p.from) && m.at.Before(p.to) {
				in, cw, cr, o, n = in+m.in, cw+m.cw, cr+m.cr, o+m.out, n+1
			}
		}
		out = append(out, map[string]any{"part": p.name, "minutes": round3(p.to.Sub(p.from).Minutes()), "messages": n,
			"tokens_in": in, "tokens_cache_write": cw, "tokens_cache_read": cr, "tokens_out": o})
	}
	return out
}
