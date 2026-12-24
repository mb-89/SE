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
)

// served runs Serve in this process with d in the folder dir, and gives its machine, its done channel and its end.
func served(t *testing.T, dir string, idle time.Duration, d Doors, parts ...Part) (Real, chan struct{}, chan error) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	done, end := make(chan struct{}), make(chan error, 1)
	r := Real{Dir: dir, Doors: d}
	go func() { end <- Serve(dir, idle, done, d, "", parts...) }()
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

// Each workspace may keep 1 GB, and few machines have that free for each one they ever saw: the hub starts all the same.
func TestRealManyWorkspaces(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := filepath.Join(t.TempDir(), "run")
	k := book{}
	for i := range 1000 {
		k["ws-"+strconv.Itoa(i)] = newToken()
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, bookFile), k.bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	done, end := make(chan struct{}), make(chan error, 1)
	go func() { end <- Serve(dir, time.Minute, done, realDoors(), "") }()
	for r := (Real{Dir: dir, Doors: realDoors()}); ; {
		if _, err := r.Standing(); err == nil {
			break
		}
		select {
		case err := <-end:
			t.Fatalf("the hub ended: %v", err)
		case <-time.After(10 * time.Millisecond):
		}
	}
	close(done)
	if err := ended(t, end); err != nil {
		t.Error(err)
	}
}

// The values of a project come over each time a new build takes over, also when nobody used the project in between.
func TestRealValuesComeOverTwice(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run")
	d := realDoors()
	d.Left = &Left{}
	var build atomic.Value
	build.Store("1")
	d.Runs, d.Program = "1", func() string { return build.Load().(string) }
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
		d.Runs = next
		_, _, end = served(t, dir, time.Second, d)
	}
	if v, err := portOf(t, b, "sentinel").Read(clock.Name); err != nil || !v.Provided {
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

// An idle hub whose door greets a session while it ends leaves its place to another hub, which knows the session. A hub
// that a person ends stays off.
func TestRealASessionAtTheIdleEndGetsAHub(t *testing.T) {
	for _, stopped := range []bool{false, true} {
		d := realDoors()
		d.Left = &Left{}
		dir := filepath.Join(t.TempDir(), "run")
		r, done, end := served(t, dir, 200*time.Millisecond, d, func(h Host) (func(), error) {
			return func() { h.Session("s-1", true) }, nil // the last hook that the door took
		})
		if stopped {
			close(done)
		}
		err := ended(t, end)
		if HandsOver(err) == stopped {
			t.Errorf("stopped by a person %v: the hub ended with %v", stopped, err)
		}
		if stopped {
			continue
		}
		if _, ok := d.Left.Sessions["s-1"]; !ok || !d.Left.Handed {
			t.Errorf("the next hub gets %+v; want the open session", *d.Left)
		}
		if ok, _ := r.Claim(); ok {
			t.Error("the start claim is free: a client could start a hub in between")
		}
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
	if _, err := port("sentinel").Answer("sentinel/check", func(msg.Message) ([]msg.Message, error) {
		time.Sleep(3500 * time.Millisecond) // the guard is stuck after 3 s
		return nil, errors.New("late")
	}); err != nil {
		t.Fatal(err)
	}
	_, _ = port("agent").Call("sentinel/check", one(t, "action/a-force-push-by-the-agent.yaml"))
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
	if err := Serve(dir, time.Second, nil, d, ""); err == nil || !asked {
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
	d := realDoors()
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
		end <- Serve(dir, time.Second, done, client, "", func(h Host) (func(), error) {
			h.Each(func(top string, _ sio.Hub) func() { opens <- top; return func() {} })
			return func() {}, nil
		})
	}()
	<-locked
	late := d
	late.Env = map[string]string{WhyEnv: "it crashed"}
	late.Left = &Left{Sessions: map[string]time.Time{"s-1": time.Now()}, Open: []string{top}}
	lost := make(chan error, 1)
	go func() { lost <- Serve(dir, time.Second, nil, late, "") }()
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

// A hub that takes the place of another one comes first: a hub that a client or se-hook starts in the gap waits for it.
func TestRealTheHubWithTheHandoverComesFirst(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := filepath.Join(t.TempDir(), "run")
	d := realDoors()
	if ok, err := (Real{Dir: dir, Doors: d}).claim(handMark); !ok || err != nil { // the last act of the hub before
		t.Fatalf("the claim: %v %v", ok, err)
	}
	gap := make(chan error, 1)
	first := d // d changes below, while this hub runs
	go func() { gap <- Serve(dir, time.Second, nil, first, "") }()
	time.Sleep(300 * time.Millisecond)
	d.Left = &Left{Handed: true}
	r, done, end := served(t, dir, time.Second, d)
	if err := ended(t, gap); !HubRuns(err) {
		t.Errorf("the hub of the gap ended with %v; want another hub runs", err)
	}
	if ok, _ := r.Claim(); !ok {
		t.Error("the claim of the handover stays")
	}
	close(done)
	if err := ended(t, end); err != nil {
		t.Errorf("the hub with the handover ended with %v", err)
	}
}

// A hub with a handover that finds another one gives it what it holds: the open sessions, and the values of each
// workspace that has none there. That is no crash, so there is no finding of one.
func TestRealAHandoverReachesTheHubThatStands(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	old := openOn(t, machine{m: newLocal(t, c), c: c}, "a", embedded(t))
	if err := portOf(t, old, "clock").Write(clock.Name, clock.Message(c.Now())); err != nil {
		t.Fatal(err)
	}
	all, err := bucketOf(t, old).All()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "run")
	d := realDoors()
	r, done, end := served(t, dir, 200*time.Millisecond, d)
	m := machine{m: r, c: d.Clock}
	used := openOn(t, m, "used", embedded(t))
	conn, _, err := Start(r, d.Clock, "a") // the hub knows the workspace, and nobody uses its values yet
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	late := d
	late.Left = &Left{Handed: true, Sessions: map[string]time.Time{"s-1": time.Now()},
		Values: map[string]map[string][]byte{"a": all, "used": all}}
	if err := Serve(dir, time.Second, nil, late, ""); !HubRuns(err) {
		t.Fatalf("the second hub ended with %v; want another hub runs", err)
	}
	if v, err := portOf(t, openOn(t, m, "a", embedded(t)), "sentinel").Read(clock.Name); err != nil || !v.Provided {
		t.Errorf("a workspace with no values: %+v %v; want the values of the handover", v, err)
	}
	if v, err := portOf(t, used, "sentinel").Read(clock.Name); err != nil || v.Provided {
		t.Errorf("a workspace in use: %+v %v; want its own values", v, err)
	}
	if v, err := portOf(t, used, "work").Read("findings/*"); err != nil || len(v.Messages) != 0 {
		t.Errorf("the findings are %+v %v; want none", v, err)
	}
	conn.Close()
	used.Close()
	select {
	case err := <-end:
		t.Errorf("the hub ended with %v while a session is open", err)
	case <-time.After(time.Second):
		close(done)
		_ = ended(t, end)
	}
}

// The hub wakes each consumer every 5 s. So the watches of a workspace share one, a slow one holds no other, and the last
// one that stops takes it away.
func TestRealTheWatchesShareOneConsumer(t *testing.T) {
	r, done, end := served(t, filepath.Join(t.TempDir(), "run"), time.Minute, realDoors())
	conn, _, err := Start(r, clock.Real{}, "ws-one")
	if err != nil {
		t.Fatal(err)
	}
	nc := conn.(natsConn).nc
	bk, err := conn.Bucket(BucketName("ws-one"), Memory)
	if err != nil {
		t.Fatal(err)
	}
	consumers := func() int {
		js, err := jetstream.New(nc)
		if err != nil {
			t.Fatal(err)
		}
		s, err := js.Stream(t.Context(), "KV_"+BucketName("ws-one"))
		if err != nil {
			t.Fatal(err)
		}
		return s.CachedInfo().State.Consumers
	}
	hold, got := make(chan struct{}), make(chan string, 9)
	var stops []func()
	for i, key := range []string{"a", "b", "b", "c"} {
		stop, err := bk.Watch(key, func(data []byte) {
			if i == 0 {
				<-hold
			}
			got <- strconv.Itoa(i) + string(data)
		})
		if err != nil {
			t.Fatal(err)
		}
		stops = append(stops, stop)
	}
	if n := consumers(); n != 1 {
		t.Errorf("%d consumers for four watches; want 1", n)
	}
	for _, k := range []string{"a", "b", "a.member"} {
		if _, err := bk.Put(k, []byte(k)); err != nil {
			t.Fatal(err)
		}
	}
	if x, y := <-got, <-got; x+y != "1b2b" && x+y != "2b1b" {
		t.Errorf("the watches of b got %s and %s", x, y)
	}
	close(hold)
	if x := <-got; x != "0a" {
		t.Errorf("the slow watch got %s; want 0a", x)
	}
	for _, stop := range stops {
		stop()
	}
	if err := waitFor(func() bool { return consumers() == 0 }); err != nil {
		t.Errorf("%d consumers after the last stop", consumers())
	}
	conn.Close()
	close(done)
	_ = ended(t, end)
}

// A hub that is ended just after its start leaves nobody who starts the next one and knows of the crash. The next one, which a client starts, tells
// it all the same: the standing file is still there. An old file can be from before a restart of the machine, and says nothing.
func TestTheNextHubKnowsOfOneThatDiedYoung(t *testing.T) {
	l, c := localMachine(t)
	put := func(ago time.Duration) {
		t.Helper()
		if err := l.Real.files(l.Dir).Write(standingFile, mustJSON(Standing{URL: "nats://gone", Since: c.Now().Add(-ago).Unix()}), owner); err != nil {
			t.Fatal(err)
		}
	}
	if l.diedYoung() {
		t.Error("no file, and a hub died")
	}
	for ago, want := range map[time.Duration]bool{0: true, 50 * time.Second: true, 2 * time.Minute: false, -time.Hour: false} {
		if put(ago); l.diedYoung() != want {
			t.Errorf("the hub stood %v ago: died young %v; want %v", ago, !want, want)
		}
	}
}
