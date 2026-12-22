package install

import (
	"strconv"
	"strings"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
)

// The renewal of SE on a cloud machine. The container starts from a disk that is kept for days, so its SE may be older
// than main. tools/cloud-setup.sh, which installed it, left a copy of itself: with --renew it takes a newer SE, and the
// hub then gives its place to the new build (hub.ErrReplaced). A person's own computer has no such copy: there SE only
// tells (story 1).
const (
	renewer = "cloud/setup.sh" // the copy, in the installation
	renewal = "cloud/renew"    // what the script says of itself: "runs <Unix time>" or "failed"
)

// RenewCommand is the hidden command that renews SE: `se renew`. The start of a session runs it in the background.
const RenewCommand = "renew"

// renewMax is how long a renewal may take: after it, "runs" is the word of one that was stopped with its machine.
const renewMax = 30 * time.Minute

// Renews says whether this SE renews itself: the cloud's setup installed it, and it is no test or development SE.
func Renews(x sio.IO) bool {
	if x.Env["CLAUDE_CODE_REMOTE"] != "true" || isolated(x) || x.Install == "" {
		return false
	}
	_, err := x.Files.Read(x.Install + "/" + renewer)
	return err == nil
}

// Renew takes a newer SE when there is one. A second renewal waits for the first and then finds nothing to do.
func Renew(x sio.IO) cli.Answer {
	if !Renews(x) {
		return cli.Refuse("this SE does not renew itself: only the one that tools/cloud-setup.sh installed in a cloud session does",
			"RUNME setup upgrade")
	}
	unlock, err := x.OS.Lock(x.Install + "/" + renewal + ".lock")
	if err != nil {
		return cli.Fail("cannot take the lock of the renewal ("+err.Error()+")", "se "+RenewCommand)
	}
	defer unlock()
	r, err := x.Programs.Run("sh", []string{x.Install + "/" + renewer, "--renew"}, "")
	if err != nil || r.Exit != 0 {
		return cli.Fail("the renewal of SE did not run ("+strings.TrimSpace(errText(err)+" "+r.Stderr)+")", "se "+RenewCommand)
	}
	return cli.Result("")
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// Renewal gives the words of the status band about the renewal, "" for none, and whether a newer SE did not install.
func Renewal(x sio.IO) (words string, failed bool) {
	if x.Install == "" {
		return "", false
	}
	b, err := x.Files.Read(x.Install + "/" + renewal)
	if err != nil {
		return "", false
	}
	what, at, _ := strings.Cut(strings.TrimSpace(string(b)), " ")
	if what == "failed" {
		return "the newer SE did not install", true
	}
	if n, err := strconv.ParseInt(at, 10, 64); err != nil || x.Clock.Now().Sub(time.Unix(n, 0)) > renewMax {
		return "", false
	}
	return "SE renews itself", false
}
