package learn

import (
	"cmp"
	"errors"
	"fmt"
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

// Retro is `se retro` (C31) for the harnesses found on this machine. Built so far: it reads the transcripts of
// every chat of the project since the last retro (C39 transcripts, CR-6 E9), else answers the harness module's
// refusal, and says what it read. The rest of the retro (repeated sequences, tool proposals, rules to switch off,
// the cleanup, the overhaul, the report in docs/retros/) and the reading of Copilot's OpenTelemetry file export
// are not built yet: a warning says so, and no report is written, so the retro stays due. It names the harness
// versions the transcripts give (C25 use 4). With Copilot as the harness, the transcripts are its OpenTelemetry
// file export: with none, the harness module's refusal names the setting (C39 error 2); reading the export is not
// built. With Copilot next to another harness, a warning says why Copilot's chats are left out.
func Retro(x sio.IO, harnesses []string) cli.Answer {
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
	entries := 0
	for _, lines := range chats {
		entries += len(lines)
	}
	from := "the start"
	if !since.IsZero() {
		from = "the last retro (" + since.UTC().Format(time.RFC3339) + ")"
	}
	var versions []string // the harness versions of the chats (C25 use 4, CR-8 H4: a session start may not know it)
	for chat := range chats {
		versions = append(versions, cmp.Or(x.Harness.Version(chat, ""), "unknown"))
	}
	a := cli.Result(fmt.Sprintf("retro %d: %d chats, %d transcript entries since %s; harness versions: %s", n+1,
		len(chats), entries, from, strings.Join(slices.Compact(slices.Sorted(slices.Values(versions))), ", ")))
	if slices.Contains(harnesses, "copilot") { // C31: every chat of the project; say which are left out
		why, remedy := "not implemented: reading Copilot's OpenTelemetry export", "none yet"
		if noExport != nil {
			why, remedy = noExport.Error(), "turn on Copilot's session log, then se retro"
		}
		a = a.Warn("Copilot chats left out ("+why+")", remedy)
	}
	return a.Warn("not implemented: repeated sequences, tool proposals, rules to switch off, cleanup and overhaul",
		"none yet; the retro stays due until it writes its report")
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
