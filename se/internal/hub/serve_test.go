package hub

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/testkit/shipped"
)

// served runs Serve in this process with d in the folder dir, and gives its machine, its done channel and its end.
func served(t *testing.T, dir string, idle time.Duration, d Doors, parts ...func(Host) (func(), error)) (Real, chan struct{}, chan error) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	done, end := make(chan struct{}), make(chan error, 1)
	r := Real{Dir: dir, Doors: d}
	var run []ModulePart
	for _, p := range parts {
		run = append(run, ModulePart{Module: "log", Run: p})
	}
	mods := shipped.Folder(t)
	go func() { end <- Serve(dir, idle, done, d, mods, run...) }()
	if err := waitFor(func() bool { _, err := r.Standing(); return err == nil }); err != nil {
		t.Fatalf("the hub does not stand: %v", err)
	}
	return r, done, end
}

func ended(t *testing.T, end chan error) error {
	t.Helper()
	select {
	case err := <-end:
		return err
	case <-time.After(10 * time.Second): // a hang guard only
		t.Fatal("the hub does not end")
		return nil
	}
}

// The values of a project come over each time a new build takes over, also when nobody used the project in between.
func TestRealValuesComeOverTwice(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run")
	d := realDoors()
	d.Left = &Left{}
	var build atomic.Value
	build.Store("1")
	d.Program = func() string { return build.Load().(string) }
	r, _, end := served(t, dir, time.Second, d)
	b, err := Open(r, d.Clock, "ws-one", embedded(t), Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if err := portOf(t, b, "clock").Write(clock.Name, clock.Message(d.Clock.Now())); err != nil {
		t.Fatal(err)
	}
	for _, next := range []string{"2", "3"} {
		build.Store(next)
		if err := ended(t, end); !errors.Is(err, ErrReplaced) {
			t.Fatalf("the hub ended with %v; want a handover", err)
		}
		_, _, end = served(t, dir, time.Second, d)
	}
	if v, err := portOf(t, b, "checks").Read(clock.Name); err != nil || !v.Provided {
		t.Errorf("after two handovers: %+v %v; want the value of the first hub", v, err)
	}
	b.Close()
	_ = ended(t, end)
}

// A hub that comes after a crash holds on while a session is open that the module host told it of. When nobody told it
// of the sessions, it holds on as if one were open.
func TestRealAHubAfterACrashHoldsOn(t *testing.T) {
	const crash = "it crashed"
	for _, x := range []struct {
		name, why string
		told      map[string]time.Time
		holds     bool
	}{
		{"no crash", "", nil, false},
		{"nobody told", crash, nil, true},
		{"no session was open", crash, (&sessions{}).kept(), false},
		{"a session was open", crash, map[string]time.Time{"s-1": time.Now()}, true},
	} {
		d := realDoors()
		d.Env, d.Left = map[string]string{WhyEnv: x.why}, &Left{}
		b, _ := json.Marshal(Left{Sessions: x.told}) // as it comes from the module host
		if err := json.Unmarshal(b, d.Left); err != nil {
			t.Fatal(err)
		}
		_, done, end := served(t, filepath.Join(t.TempDir(), "run"), 200*time.Millisecond, d)
		select {
		case <-end:
			if x.holds {
				t.Errorf("%s: the hub ended idle", x.name)
			}
		case <-time.After(time.Second):
			if !x.holds {
				t.Errorf("%s: the idle hub holds on", x.name)
			}
		}
		close(done)
	}
}

// A part that was stuck and came back is no reason to end the hub: its finding becomes a warning. The first look
// finds the tries of this minute used up; without a new look, the hub would end once they are free.
func TestRealAPartThatCameBackIsLeftAlone(t *testing.T) {
	d := realDoors()
	free := strconv.FormatInt(time.Now().Add(5*time.Second-faultWindow).Unix(), 10)
	d.Env = map[string]string{againEnv: free + "," + free + "," + free}
	bus := make(chan sio.Hub, 1)
	_, done, end := served(t, filepath.Join(t.TempDir(), "run"), 10*time.Second, d, func(h Host) (func(), error) {
		hb, _ := h.Workspace("/w/a")
		bus <- hb
		return func() {}, nil
	})
	hb := <-bus
	port := func(instance string) sio.HubPort {
		p, err := hb.Port(instance)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	if _, err := port("process").Answer("guard/check", func(msg.Message) ([]msg.Message, error) {
		time.Sleep(3500 * time.Millisecond) // the guard is stuck after 3 s
		return nil, errors.New("late")
	}); err != nil {
		t.Fatal(err)
	}
	_, _ = port("agent").Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml"))
	stuckAs := func(severity string) func() bool {
		return func() bool {
			v, err := port("work").Read("findings/*")
			return err == nil && len(v.Messages) == 1 && v.Messages[0].(*msg.Finding).Severity == severity
		}
	}
	for _, severity := range []string{"critical", "warning"} {
		if err := waitFor(stuckAs(severity)); err != nil {
			t.Errorf("no %s finding of the stuck part", severity)
		}
	}
	select {
	case err := <-end:
		t.Errorf("the hub ended with %v; want it to go on", err)
	case <-time.After(4 * time.Second):
		close(done)
	}
}

// A record that is deleted leaves no text in the hub's store: a note is private, and the retro that took it deletes it.
func TestRealADeletedRecordLeavesTheDisk(t *testing.T) {
	d := realDoors()
	dir, store := filepath.Join(t.TempDir(), "run"), t.TempDir()
	d.Store = store
	r, done, end := served(t, dir, 10*time.Second, d)
	b, err := Open(r, d.Clock, "ws-one", embedded(t), Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	holds := func() (n int) {
		_ = filepath.WalkDir(store, func(p string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() {
				raw, _ := os.ReadFile(p)
				n += bytes.Count(raw, []byte("quince"))
			}
			return nil
		})
		return n
	}
	kept, err := b.conn.Bucket("notes_ws-one", File)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"n-1", "n-2"} {
		if _, err := kept.Put(k, []byte("quince "+k)); err != nil {
			t.Fatal(err)
		}
	}
	if err := waitFor(func() bool { return holds() == 2 }); err != nil {
		t.Fatalf("the store holds the text %d times; want 2", holds())
	}
	for _, k := range []string{"n-1", "n-1", "none"} { // a record that is gone is no error
		if err := kept.Delete(k); err != nil {
			t.Fatal(err)
		}
	}
	if err := waitFor(func() bool { return holds() == 1 }); err != nil {
		t.Errorf("after the delete the store holds the text %d times; want the other note alone", holds())
	}
	if got, _, err := kept.Get("n-2"); err != nil || string(got) != "quince n-2" {
		t.Errorf("the other note: %q %v", got, err)
	}
	js, err := jetstream.New(b.conn.(*lasting).conn.(natsConn).nc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := js.CreateKeyValue(t.Context(), jetstream.KeyValueConfig{Bucket: "old_ws-one", MaxBytes: 1 << 20}); err != nil {
		t.Fatal(err)
	}
	old, err := b.conn.Bucket("old_ws-one", File) // as an earlier SE made it
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.Put("n-1", []byte("text")); err != nil {
		t.Fatal(err)
	}
	if err := old.Delete("n-1"); err != nil {
		t.Errorf("a delete in a bucket of an earlier SE: %v", err)
	}
	b.Close()
	close(done)
	_ = ended(t, end)
}

// A hub that does not have the lock yet leaves the store folder alone: the hub that has it empties the folder.
func TestTheStoreFolderIsOfTheHubWithTheLock(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run")
	d := realDoors()
	asked := false
	d.Lock = func(string) (func(), bool, error) {
		asked = true
		if _, err := os.Stat(filepath.Join(dir, jsFolder)); err == nil {
			t.Error("the hub made the store folder before it had the lock")
		}
		if _, err := os.Stat(dir); err != nil {
			t.Errorf("the lock has no folder: %v", err)
		}
		return nil, false, errors.New("no lock")
	}
	if err := Serve(dir, time.Second, nil, d, shipped.Folder(t)); err == nil || !asked {
		t.Errorf("the hub with no lock ended with %v, asked %v", err, asked)
	}
}

// After a crash a client can start a hub before the module host starts one. The hub of the module host then finds the
// lock taken, and tells the other one what the crashed hub had open, once that one stands: the standing file is still
// the one of the crashed hub.
func TestRealTheWordAfterACrashReachesTheHubThatStands(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir, top := filepath.Join(t.TempDir(), "run"), t.TempDir()
	d, mods := realDoors(), shipped.Folder(t)
	if err := d.files(dir).Write(standingFile, mustJSON(Standing{URL: "nats://127.0.0.1:1", Admin: "gone"}), owner); err != nil {
		t.Fatal(err)
	}
	opens := make(chan string, 1)
	locked, goOn := make(chan struct{}), make(chan struct{})
	client := d
	client.Lock = func(p string) (func(), bool, error) {
		unlock, held, err := d.Lock(p)
		close(locked)
		<-goOn // it has the lock and does not stand yet
		return unlock, held, err
	}
	done, end := make(chan struct{}), make(chan error, 1)
	go func() {
		end <- Serve(dir, time.Second, done, client, mods, ModulePart{Module: "log", Run: func(h Host) (func(), error) {
			h.Each(func(top string, _ sio.Hub) func() { opens <- top; return func() {} })
			return func() {}, nil
		}})
	}()
	<-locked
	late := d
	late.Env = map[string]string{WhyEnv: "it crashed"}
	late.Left = &Left{Sessions: map[string]time.Time{"s-1": time.Now()}, Open: []string{top}}
	lost := make(chan error, 1)
	go func() { lost <- Serve(dir, time.Second, nil, late, mods) }()
	time.Sleep(100 * time.Millisecond)
	close(goOn)
	if err := ended(t, lost); !HubRuns(err) {
		t.Errorf("the second hub ended with %v; want another hub runs", err)
	}
	select {
	case got := <-opens:
		if got != top {
			t.Errorf("opened %s; want %s", got, top)
		}
	case <-time.After(5 * time.Second):
		t.Error("the hub that stands does not open the project of the crashed one")
	}
	select {
	case err := <-end:
		t.Errorf("the hub ended with %v while a session is open", err)
	case <-time.After(2500 * time.Millisecond):
		close(done)
		_ = ended(t, end)
	}
}
