package learn

import (
	"errors"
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
	names, err := x.Files.List(retrosDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return landings, false, err
	}
	retros := 0
	for _, n := range names {
		if strings.HasSuffix(n, ".md") {
			retros++
		}
	}
	return landings, every > 0 && landings >= (retros+1)*every, nil
}

// Retro is `se retro` (C31) for the harnesses found on this machine. Built so far: it reads the transcripts of
// every chat of the project since the last retro (C39 transcripts, CR-6 E9), else answers the harness module's
// refusal. The retro report and the Copilot transcripts (OpenTelemetry file export) are not built yet.
func Retro(x sio.IO, harnesses []string) cli.Answer {
	if slices.Equal(harnesses, []string{"copilot"}) {
		return cli.Stub
	}
	if _, err := x.Harness.Transcripts(lastRetro(x), Transcript(x)); err != nil {
		return cli.Refuse(err.Error(), "turn on the harness's session log, then se retro")
	}
	return cli.Stub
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
