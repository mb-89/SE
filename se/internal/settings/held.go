package settings

import (
	"encoding/json"
	"slices"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/keep/confirmed"
)

// Held keeps the texts that the settings files had before the calls that run. A change of se.yaml starts the modules of SE again, so it
// lives longer than one Service: the process hands it from one to the next, and the file heldFile gives it to the next process.
type Held struct {
	mu   sync.Mutex
	list []*hold // the oldest first
	read bool    // the file was read, or the list is newer
}

// heldFile holds the list on this machine only, beside the records.
const heldFile = confirmed.Kept + "held.json"

const (
	// longest is how long a call may run and still get its text put back. Nobody tells the end of a call that the person refused.
	longest = time.Hour
	// mostHeld bounds the calls whose end nobody told, and mostAny the texts for the calls that name no settings file.
	mostHeld = 64
	mostAny  = 8
)

// AnyCall stands for each call that names no settings file: they share the text of se.yaml, which is held once until it changes.
const AnyCall = "any"

// hold is what the settings files were before a call.
type hold struct {
	Call   string          `json:"call"`
	From   time.Time       `json:"from"`
	Head   string          `json:"head"` // the sum of se.yaml in the last commit; Unsaid: Git did not tell it
	Files  map[string]base `json:"files"`
	Folder bool            `json:"folder,omitempty"` // the call named the folder of the chats: a file that is not in Files was not there
	Proof  string          `json:"proof"`            // the ID of the record of se.yaml: when it changed, records were lost
}

// base is one settings file before a call. ID and N say which writes its text has.
type base struct {
	Text  []byte `json:"text"` // nil: no file
	ID    string `json:"id,omitempty"`
	N     int    `json:"n,omitempty"`
	Link  bool   `json:"link,omitempty"`  // it was a link to a file
	Doubt string `json:"doubt,omitempty"` // why nothing may be put back
}

// load reads the list that an earlier process left, once.
func (l *Held) load(f sio.Files) {
	if l.read {
		return
	}
	l.read = true
	if b, err := f.Read(heldFile); err == nil {
		_ = json.Unmarshal(b, &l.list) // a file that does not read holds nothing: the end of the call says so
		l.list = slices.DeleteFunc(l.list, func(h *hold) bool { return h == nil })
	}
}

// expire takes out the calls that are too old at the time now. The texts for the other calls stay, however old: they are those of now.
func (l *Held) expire(now time.Time) {
	l.list = slices.DeleteFunc(l.list, func(x *hold) bool { return x.Call != AnyCall && now.Sub(x.From) > longest })
}

// add puts h at the end of the list, without those that are too many, and writes it.
func (l *Held) add(f sio.Files, h *hold) error {
	n := 0
	for _, x := range l.list {
		if x.Call == AnyCall {
			n++
		}
	}
	l.list = slices.DeleteFunc(l.list, func(x *hold) bool {
		if x.Call != AnyCall || h.Call != AnyCall {
			return false
		}
		n--
		return n >= mostAny-1 // the oldest of them come first
	})
	l.list = append(l.list[max(0, len(l.list)+1-mostHeld-mostAny):], h)
	return l.save(f)
}

func (l *Held) save(f sio.Files) error {
	b, err := json.Marshal(l.list)
	if err != nil {
		return err
	}
	return f.Write(heldFile, append(b, '\n'), ModuleName)
}

// find gives the place of the last hold of the call; was, when given, is the sum of the se.yaml that it held. -1: none.
func (l *Held) find(call, was string) int {
	for i, x := range slices.Backward(l.list) {
		if x.Call == call && (was == "" || confirmed.Sum(x.Files[ProjectFile].Text) == was) {
			return i
		}
	}
	return -1
}
