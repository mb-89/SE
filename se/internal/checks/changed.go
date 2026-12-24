package checks

import (
	"bytes"
	"errors"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/settings"
)

// changedRule is the rule of a settings file that changed while a command of the agent ran.
const changedRule = string(errid.SettingsChanged)

// SettingsChanged keeps for the person that these settings files changed while a command of the agent ran. The file of a chat holds for
// that chat alone and is in no commit, so it is an information, and stops no release. The agent hears it in any case.
func SettingsChanged(x sio.IO, ps []string) {
	var fs []Finding
	for _, p := range ps {
		f := Finding{Rule: changedRule, Path: p, Severity: "info", Cause: p + " changed while a command of the agent ran: is the change yours?",
			Remedy: "look at the change; take it back when it is not yours"}
		if p == settings.ProjectFile {
			f.Severity = "warning"
		}
		fs = append(fs, f)
	}
	_ = Apply(x, fs) // with no hub nobody keeps findings: the agent was told to tell the person
}

// inHead says whether the finding f of SettingsChanged has no use any more: the last commit has the file as it is, so the change is
// committed, where the person reads it, or taken back; or it was the file of a chat, and is gone.
func inHead(x sio.IO, f Finding) bool {
	if f.Rule != changedRule || x.VCS == nil {
		return false
	}
	is, err := x.Files.Read(f.Path)
	was, no := x.VCS.Show("HEAD", f.Path)
	return err == nil && no == nil && bytes.Equal(was, is) || errors.Is(err, sio.ErrNotFound) && errors.Is(no, sio.ErrNotFound)
}
