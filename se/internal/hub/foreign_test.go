package hub

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
)

// The hub knows an installed module by the account of its program, not by what it says of itself. So it reaches no
// record on the disk, whatever names it gives: there are the notes of the person and the log. Its findings are its own, and it
// opens and ends no session.
func TestAnInstalledModuleReachesNoRecordOfAnother(t *testing.T) {
	h := newHostRig(t)
	own := keptBus{h.bus}
	names := sio.RecordNames{Bucket: "notes-test", Stream: "LOG_test", Subjects: []string{"log.>"}}
	var kept, cleared, sessions []string
	var ends [2]Conn // of the hub and of the module
	for i := range ends {
		c, err := h.sup.c.Dial("SE_MOD_sample")
		if err != nil {
			t.Fatal(err)
		}
		ends[i] = c
	}
	hc, mc := ends[0], ends[1]
	f, err := newForward(hc, Host{Workspace: func(string) (sio.Hub, bool) { return own, true }, Touch: func() {},
		Finding: func(x msg.Finding) { kept = append(kept, x.ID) }, Clear: func(id string) { cleared = append(cleared, id) },
		Session: func(id string, _ bool) { sessions = append(sessions, id) }}, []string{"checks"}, "sample")
	if err != nil {
		t.Fatal(err)
	}
	defer f.close()
	end := f.starter(h.top, own)
	defer end()
	r := module.Remote(mc, nil)
	hb, ok := r.Workspace(h.top)
	if !ok {
		t.Fatal("no workspace")
	}
	refusedTo := func(what string, err error) {
		t.Helper()
		if x := (*msg.Refusal)(nil); !errors.As(err, &x) || x.ID != errid.HubModuleOther {
			t.Errorf("%s: %v; want %s", what, err, errid.HubModuleOther)
		}
	}
	_, err = hb.(sio.Recorder).Bucket("checks", names)
	refusedTo("the notes", err)
	_, err = hb.(sio.Recorder).Stream("checks", names)
	refusedTo("the log", err)
	r.Finding(msg.Finding{ID: "hub.part.stuck@x"})
	r.Clear("hub.part.stuck@x")
	b2, _ := json.Marshal(module.Session{ID: "s-1"})
	_, _ = mc.Request(module.SessionSubject, b2, time.Second)
	if err := waitFor(func() bool { return len(cleared) == 1 }); err != nil || kept[0] != cleared[0] || kept[0] == "hub.part.stuck@x" || len(sessions) != 0 {
		t.Errorf("kept %v, cleared %v, sessions %v; want its own finding and no session", kept, cleared, sessions)
	}
}
