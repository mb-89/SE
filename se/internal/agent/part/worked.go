package part

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"sync"

	"se/internal/agent/statusbar"
	sio "se/internal/io"
	"se/internal/io/files"
)

// workedMost is how many sessions the file keeps: those that changed their project last.
const workedMost = 100

// worked keeps the project in which each session worked last, in sio.WorkedFile: se in the shell and the agent's tools read
// it there. It writes only when a session goes to another project.
type worked struct {
	files statusbar.Files
	path  string

	mu  sync.Mutex
	all []sio.Worked
	had bool // the file was read
}

func (w *worked) read() {
	if !w.had {
		w.had = true
		if b, err := w.files.Read(w.path); err == nil {
			_ = json.Unmarshal(b, &w.all) // a broken file: the next write makes it whole
		}
	}
}

// Take says that the session chat works in the repository at top now.
func (w *worked) Take(chat, top string) {
	top = filepath.ToSlash(top)
	w.mu.Lock()
	defer w.mu.Unlock()
	w.read()
	of := func(x sio.Worked) bool { return x.Chat == chat }
	if i := slices.IndexFunc(w.all, of); i >= 0 && w.all[i].Top == top {
		return
	}
	w.all = append(slices.DeleteFunc(w.all, of), sio.Worked{Chat: chat, Top: top})
	w.all = w.all[max(0, len(w.all)-workedMost):]
	b, _ := json.Marshal(w.all)
	_ = w.files.Write(w.path, b, files.Installer) // a failed write: the shell asks which project, and the next change tries again
}

// Last gives the repository in which the session chat worked last; "" when nobody knows.
func (w *worked) Last(chat string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.read()
	i := slices.IndexFunc(w.all, func(x sio.Worked) bool { return x.Chat == chat })
	if i < 0 {
		return ""
	}
	return w.all[i].Top
}
