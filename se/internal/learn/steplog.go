package learn

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
)

const (
	stepLogPath   = ".se/step.log"
	stepLogFormat = "step-log/1"
)

// StepLog writes the step costs of the agent that ended (C11, F21): one line in .se/step.log for what the chat's
// transcript holds since the last line: `<step>\t<start>\t<end>\t<commands, joined by "; ">[\ttokens <n>]`. The
// times come from the transcript, the tokens are input plus output where the transcript has them, and step is the
// open step ("" for none, written "-"). Nothing new in the transcript: no line. The agent's work goes on whatever
// happens here: a transcript that cannot be read is a warning.
func StepLog(x sio.IO, ev sio.Event, step string) cli.Answer {
	lines, err := x.Harness.Transcript(ev.Chat)
	if err != nil {
		return cli.Result("").Warn("no step log for chat "+ev.Chat+" ("+err.Error()+")", "check the harness's session log")
	}
	var since time.Time // the start: no line yet
	if old, _ := stepLines(x); len(old) > 0 {
		since = old[len(old)-1].end
	}
	var start, end time.Time
	var cmds []string
	tokens := 0
	for _, l := range lines {
		e, ok := readEntry(l)
		if !ok || !e.at.After(since) {
			continue
		}
		if start.IsZero() {
			start = e.at
		}
		end = e.at
		tokens += e.tokens
		for _, c := range e.calls {
			if c.tool == "Bash" && c.command != "" {
				cmds = append(cmds, strings.Join(strings.Fields(c.command), " "))
			}
		}
	}
	if start.IsZero() {
		return cli.Result("")
	}
	f := []string{stepName(step), start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339), strings.Join(cmds, "; ")}
	if tokens > 0 {
		f = append(f, "tokens "+strconv.Itoa(tokens))
	}
	if _, err := x.Files.Head(stepLogPath, formatLine+stepLogFormat, owner); err != nil {
		return cli.Result("").Warn("cannot write "+stepLogPath+" ("+err.Error()+")", "make "+stepLogPath+" a file SE can append to")
	}
	if err := x.Files.Append(stepLogPath, strings.Join(f, "\t"), owner); err != nil {
		return cli.Result("").Warn("cannot write "+stepLogPath+" ("+err.Error()+")", "make "+stepLogPath+" a file SE can append to")
	}
	return cli.Result("")
}

// stepName gives the step of a line: "-" for none.
func stepName(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// stepLine is one line of the step log.
type stepLine struct {
	step       string
	start, end time.Time
}

// stepLines gives the lines of the step log that it can read; none when there is no log.
func stepLines(x sio.IO) ([]stepLine, error) {
	b, err := x.Files.Read(stepLogPath)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var out []stepLine
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Split(l, "\t")
		if len(f) < 3 {
			continue
		}
		s, err1 := time.Parse(time.RFC3339, f[1])
		e, err2 := time.Parse(time.RFC3339, f[2])
		if err1 == nil && err2 == nil {
			out = append(out, stepLine{f[0], s, e})
		}
	}
	return out, nil
}

// mostTime names the step with the most time in the step log since the time, with its share (C31 use 1).
func mostTime(x sio.IO, since time.Time) string {
	ls, _ := stepLines(x)
	per := map[string]time.Duration{}
	var all time.Duration
	for _, l := range ls {
		if !l.start.Before(since) {
			per[l.step] += l.end.Sub(l.start)
			all += l.end.Sub(l.start)
		}
	}
	if all <= 0 {
		return "most time: no step logged"
	}
	top := slices.MaxFunc(slices.Sorted(maps.Keys(per)), func(a, b string) int { return int(per[a] - per[b]) })
	return fmt.Sprintf("most time: %s (%d %%)", top, per[top]*100/all)
}
