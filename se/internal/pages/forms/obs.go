package forms

import (
	"path"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/pages/frame"
)

// StyleEnv names a folder with the style of the pages; without it the style is the folder obs-style of the installation.
const StyleEnv = "SE_OBS_STYLE"

// getObs installs what makes a page of notes: obs, obs-html and their style.
const getObs = `uv tool install "git+https://github.com/mb-89/obs-html@` + frame.StyleBranch + `" --with-executables-from obs, ` +
	`and git clone -b ` + frame.StyleBranch + ` https://github.com/mb-89/obs-html-style-generic ~/.se/obs-style`

// builder gives the door that makes one HTML file of a page of notes with obs and obs-html.
func builder(f frame.Frame, onPath func(program string) bool) func(frame.Page) ([]byte, error) {
	return func(p frame.Page) ([]byte, error) {
		missing := ""
		for _, program := range []string{"obs-document", "obs-html"} {
			if missing == "" && !onPath(program) {
				missing = program + " is not on the PATH"
			}
		}
		if missing == "" && frame.CheckStyle(f.Files, f.Style) != nil {
			missing = "the folder " + f.Style + " holds no style"
		}
		if missing != "" {
			return nil, msg.Refuse(errid.PagesObs, missing, "obs-html and its style make this page", getObs)
		}
		out := path.Join(f.Temp, "se-page.html")
		defer func() { _ = f.Files.Remove(out, "") }()
		if err := f.Build(p, out); err != nil {
			return nil, err
		}
		return f.Files.Read(out)
	}
}

// styleOf gives the folder of the style.
func styleOf(env map[string]string) string {
	if s := env[StyleEnv]; s != "" {
		return s
	}
	return sio.Home(env) + "/.se/obs-style"
}
