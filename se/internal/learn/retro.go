package learn

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
)

const retrosDir = "docs/retros"

// RetroDue says whether a retro is due (F22, E9): the last landing number, from the `SE-Landing:` trailers of
// HEAD's history (C18), has reached one more retro every `every` landings than the retro reports in docs/retros/.
func RetroDue(x sio.IO, every int) (landings int, due bool, err error) {
	log, err := x.Git.Log("HEAD")
	if err != nil {
		return 0, false, err
	}
	for _, c := range log {
		if n, err := strconv.Atoi(c.Trailers.Get("SE-Landing")); err == nil && n > landings {
			landings = n
		}
	}
	retros, err := retros(x.Files)
	if err != nil {
		return landings, false, err
	}
	return landings, every > 0 && landings >= (retros+1)*every, nil
}

// retros counts the retro reports in docs/retros/.
func retros(f sio.Files) (int, error) {
	names, err := f.List(retrosDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return 0, err
	}
	n := 0
	for _, name := range names {
		if strings.HasSuffix(name, ".md") {
			n++
		}
	}
	return n, nil
}

// Retro is `se retro` (C31) for the harnesses found on this machine. It reads the transcripts of every chat of the
// project since the last retro (C39 transcripts, CR-6 E9), else answers the harness module's refusal. A transcript
// line that is not JSON is named in a warning, and the retro works from the rest (UC9 f1). The miner finds the
// repeated sequences and the tool proposals (F23); the person answers each proposal on t (C31 use 1). The report
// names the chats and the harness versions they give (C25 use 4), the sequences, the refusals of the op log since
// the last retro with a sample of them (F22), and ends with "Anything else?". Not built yet, and said in a warning:
// rules to switch off, the cleanup of worktrees and branches, RAID conditions, debts, the overhaul, the proposal
// files and the report in docs/retros/ (so the retro stays due). With Copilot as the harness, the transcripts are
// its OpenTelemetry file export: with none, the harness module's refusal names the setting (C39 error 2); reading
// the export is not built. With Copilot next to another harness, a warning says why Copilot's chats are left out.
func Retro(x sio.IO, harnesses []string, t cli.Term) cli.Answer {
	_, noExport := x.Harness.Export(x.Env)
	if slices.Equal(harnesses, []string{"copilot"}) {
		if noExport != nil {
			return cli.Refuse(noExport.Error(), "turn on the harness's session log, then se retro")
		}
		return cli.Stub()
	}
	since := lastRetro(x)
	chats, err := x.Harness.Transcripts(since, Transcript(x))
	if err != nil {
		return cli.Refuse(err.Error(), "turn on the harness's session log, then se retro")
	}
	n, err := retros(x.Files)
	if err != nil {
		return cli.Fail("cannot list "+retrosDir+" ("+err.Error()+")", "check the folder, then se retro again")
	}
	refused, err := refusals(x, since)
	if err != nil {
		return cli.Fail("cannot read "+opLogPath+" ("+err.Error()+")", "check the op log, then se retro again")
	}
	entries := 0
	var versions []string // the harness versions of the chats (C25 use 4, CR-8 H4: a session start may not know it)
	var verbs [][]string
	var warn []cli.Note
	for _, chat := range slices.Sorted(maps.Keys(chats)) {
		entries += len(chats[chat])
		versions = append(versions, cmp.Or(x.Harness.Version(chat, ""), "unknown"))
		v, bad := calls(chats[chat])
		verbs = append(verbs, v)
		if len(bad) > 0 {
			warn = append(warn, cli.Note{Cause: fmt.Sprintf("the transcript of chat %s cannot be read: %d of %d lines are not JSON (line %d first); the retro works from the rest",
				chat, len(bad), len(chats[chat]), bad[0]), Remedy: "check the harness's session log of chat " + chat})
		}
	}
	from := "the start"
	if !since.IsZero() {
		from = "the last retro (" + since.UTC().Format(time.RFC3339) + ")"
	}
	seqs := mine(verbs)
	var proposals []Sequence
	for _, s := range seqs {
		if s.Count >= proposeAt {
			proposals = append(proposals, s)
		}
	}
	head := fmt.Sprintf("retro %d: %s, %s, %s", n+1, count(len(seqs), "repeated sequence", "repeated sequences"),
		count(len(proposals), "tool proposal", "tool proposals"), count(0, "rule to switch off", "rules to switch off"))
	var lines []string
	var accepted []string
	if len(proposals) == 0 {
		lines = append(lines, head)
	} else {
		if t.In != nil {
			t.In = bufio.NewReader(t.In) // one reader for all answers
		}
		if t.Out == nil {
			t.Out = io.Discard
		}
		fmt.Fprintln(t.Out, head+"; accept each?")
		for i, p := range proposals {
			if t.Confirm(fmt.Sprintf("tool proposal %d: %s. Accept?", i+1, p)) {
				accepted = append(accepted, strconv.Itoa(i+1))
			}
		}
		fmt.Fprintln(t.Out)
	}
	lines = append(lines, fmt.Sprintf("read %d chats, %d transcript entries since %s; harness versions: %s", len(chats),
		entries, from, strings.Join(slices.Compact(slices.Sorted(slices.Values(versions))), ", ")))
	for _, s := range seqs {
		lines = append(lines, "  "+s.String())
	}
	if len(proposals) > 0 {
		switch len(accepted) {
		case 0:
			lines = append(lines, "accepted: no tool proposal")
		case 1:
			lines = append(lines, "accepted: tool proposal "+accepted[0])
		default:
			lines = append(lines, "accepted: tool proposals "+strings.Join(accepted, ", "))
		}
	}
	lines = append(lines, refusalLines(refused, from)...)
	lines = append(lines, "Anything else?")
	a := cli.Result(strings.Join(lines, "\n"))
	for _, w := range warn {
		a = a.Warn(w.Cause, w.Remedy)
	}
	if slices.Contains(harnesses, "copilot") { // C31: every chat of the project; say which are left out
		why, remedy := "SE does not read Copilot's OpenTelemetry export yet", "review Copilot's chats by hand"
		if noExport != nil {
			why, remedy = noExport.Error(), "turn on Copilot's session log, then se retro"
		}
		a = a.Warn("Copilot chats left out ("+why+")", remedy)
	}
	return a.Warn("the retro does not do these parts yet: rules to switch off, cleanup of worktrees and branches, RAID conditions, debts, overhaul, proposal files and the report in "+retrosDir+"; so the retro stays due",
		"do the parts you need by hand")
}

// count gives "1 tool proposal" or "3 tool proposals".
func count(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + more
}

// sampleSize is the most refusals the retro shows for the person to check for false ones (F22).
const sampleSize = 3

// refusalLines count the refusals and show a sample of them, spread over the time since from: each false one
// becomes a test (C31).
func refusalLines(refused [][]string, from string) []string {
	lines := []string{fmt.Sprintf("refusals since %s: %d", from, len(refused))}
	if len(refused) == 0 {
		return lines
	}
	lines[0] += "; a sample to check for false ones (each false refusal becomes a test):"
	k := min(sampleSize, len(refused))
	for i := range k {
		f := refused[i*(len(refused)-1)/max(1, k-1)]
		lines = append(lines, "  "+strings.Join(f, " "))
	}
	return lines
}

// refusals gives the op-log lines with the result "refused" since the time (C06): time, source, operation and
// details of each.
func refusals(x sio.IO, since time.Time) ([][]string, error) {
	ls, err := logLines(x)
	var out [][]string
	for _, l := range ls {
		f := strings.Split(l, "\t")
		if len(f) < 4 || f[3] != "refused" {
			continue
		}
		if at, err := time.Parse(time.RFC3339, f[0]); err == nil && at.Before(since) {
			continue
		}
		out = append(out, append(f[:3:3], f[4:]...))
	}
	return out, err
}

// lastRetro is the time of the last retro: the date of the newest commit that changed a report in docs/retros/;
// the zero time when there is none.
func lastRetro(x sio.IO) time.Time {
	log, _ := x.Git.Log("HEAD") // a repository with no commit has no retro
	for _, c := range log {
		if slices.ContainsFunc(c.Files, func(f string) bool { return strings.HasPrefix(f, retrosDir+"/") }) {
			return c.Date
		}
	}
	return time.Time{}
}
