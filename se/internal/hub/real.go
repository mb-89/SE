package hub

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	sio "se/internal/io"
	"se/internal/module"
	"se/internal/resolve"
)

// Real is the real machine: the runtime folder Dir, and the daemon's command (Exe with Args and Env). The hub is no
// door (DEC-U63): it reaches the files, the processes and the clock through Doors. The standing file and the claim
// are ported from quackitect (door.go claims, main.go standingOf) through SP1's probe.
type Real struct {
	Dir  string
	Exe  string
	Args []string
	Env  []string
	Doors
}

// Doors are the doors the hub reaches the outside world through; a main builds the real ones.
type Doors struct {
	// Files gives the files module of the runtime folder dir, private to the user, where owners names the element
	// of each file.
	Files   func(dir string, owners map[string]string) sio.Files
	Process sio.Process
	Clock   sio.Clock
	// Lock takes the hub's OS lock at once or says it is held (osdoor.Real.TryLock, HUB1.4 S1).
	Lock TryLock
	// Procs starts the module programs (programs.Modules, HUB1.4 S17).
	Procs Procs
	// Program gives the stamp of the daemon's program file (programs.StampOf): "" when the file is gone; nil:
	// the daemon does not follow its program (HUB1.10).
	Program func() string
	// Gone says of a program file with no stamp whether SE was removed. false: an install puts another file in its place,
	// which on Windows leaves none for a moment. nil: it was removed.
	Gone func() bool
	// Runs is the stamp of the build that this process runs (programs.Process.Stamp): the file can be a newer one from the
	// first moment on.
	Runs string
	// Folder gives the stamp of the top folder of a workspace: another one when the folder is another one, or when it
	// becomes or stops being an SE project; "" when it is gone. nil: the daemon does not follow the folders.
	Folder func(top string) string
	// Stamp gives the stamp of the file at path, another one after each write; "": it is gone. nil: the daemon does not follow its
	// standing file.
	Stamp func(path string) string
	// ModuleHost is the command of the module host, its program and the parts it runs (MOD1.9.2 H3); none: the
	// daemon starts no module host.
	ModuleHost []string
	// Apart are the parts that the module host does not run: the same program starts once more for each (module.yaml apart).
	Apart []resolve.Apart
	// Modules are the installed modules beside SE's own: each runs as a program of its own (MOD1.15). When one comes, goes
	// or is replaced, the hub hands over to a new one, as after an install of SE. nil: none.
	Modules *Modules
	// Version is the version of SE that the daemon belongs to, for its services; "": not installed.
	Version string
	// Env is the environment that the daemon gives its parts (Host.Env).
	Env map[string]string
	// Store is the absolute JetStream store folder, <state>/se/hub/jetstream (LOG1.4 L5): it holds the log and the
	// local notes, so it is not emptied. "": the folder jetstream in the runtime folder.
	Store string
	// Left is what the last daemon left to this one, and at a handover what this one leaves to the next (HandsOver).
	// nil: the daemon takes and leaves nothing.
	Left *Left
	// Yield closes the port of the door that this daemon got from the last one, when another daemon stands or starts: that one waits for it. nil:
	// it got none.
	Yield func()
	// Ends keeps why the hub and its programs ended (programs.Ends); nil: nothing is kept.
	Ends Ends
	// inside is the daemon of a Local, in the process of its clients: its server opens no port. nil: a daemon of its own.
	inside *localHub
}

// Ends keeps why the hub and its programs ended, also after the hub that knew it is gone.
type Ends interface {
	// Crashed gives the last words of the hub before this one, "" for none, and keeps those of this one from now on.
	Crashed() string
	// Note adds the end of who at now to a short list.
	Note(now time.Time, who, why string)
}

// noted gives why the hub before this one ended, for the finding of this one, and adds it to the list: why is what the starter of this
// one says, "" for nothing, and words are the last ones of the hub before.
func (d Doors) noted(why, words string) string {
	rest, crash := strings.CutPrefix(why, crashedWord)
	switch {
	case words != "":
		if !crash {
			rest = "; " + why
		}
		why = crashedWord + " (" + words + ")" + strings.TrimSuffix(rest, "; ")
	case crash:
		why = crashedWord + " and left no word, as when another program kills it or no memory is left" + rest
	}
	if why != "" && d.Ends != nil {
		d.Ends.Note(d.Clock.Now(), "hub", why)
	}
	return why
}

// Modules is the folder of the installed modules (resolve.ReadInstalled).
type Modules struct {
	Folder fs.FS
	// Program gives the program of a module and the stamp of its file, "" for none.
	Program func(module string) (path, stamp string)
	// Stamp gives the stamp of the folder: another one once a module came, went or was replaced.
	Stamp func() string
}

// now gives the stamp of the folder, "" for no installed modules.
func (m *Modules) now() string {
	if m == nil || m.Stamp == nil {
		return ""
	}
	return m.Stamp()
}

// ModulesIn gives the installed modules in the folder dir: the program of a module is the file of its name in its folder. file
// gives the name of a program's file on this system, and stamp the stamp of a file, "" for none.
func ModulesIn(dir string, folder fs.FS, file, stamp func(string) string) *Modules {
	return &Modules{Folder: folder, Stamp: func() string { return stamp(dir) }, Program: func(module string) (string, string) {
		p := filepath.Join(dir, module, file(module))
		return p, stamp(p)
	}}
}

// installed gives the contracts of SE with the installed modules, and a component for each of them.
func (d Doors) installed() (Contracts, []Component, error) {
	if d.Modules == nil {
		c, err := Embedded()
		return c, nil, err
	}
	c, err := With(resolve.ReadInstalled(d.Modules.Folder))
	var out []Component
	for _, m := range c.Installed.Modules {
		program, stamp := d.Modules.Program(m.Element)
		out = append(out, Component{Name: m.Element, Version: VersionOf(hostVersion, []byte(stamp)), Program: program, Hub: true, Enabled: true, Parts: []string{m.Element}})
	}
	return c, out, err
}

// files gives the files module of the runtime folder dir; the hub owns its files.
func (d Doors) files(dir string) sio.Files {
	return d.Files(dir, map[string]string{folderMark: owner, standingFile: owner, claimFile: owner, bookFile: owner,
		jsFolder + "/": owner})
}

// read reads the file at path, outside the runtime folder: the install records (HUB1.4).
func (d Doors) read(path string) ([]byte, error) {
	return d.Files(filepath.Dir(path), nil).Read(filepath.Base(path))
}

// ForSE gives the real machine of SE: the runtime folder dir (see Dir), and exe with args as the daemon.
func ForSE(dir, exe string, args []string, env map[string]string, d Doors) (Real, error) {
	if exe == "" {
		return Real{}, errors.New("no program of the hub")
	}
	var vars []string
	for k, v := range env {
		vars = append(vars, k+"="+v)
	}
	return Real{Dir: dir, Exe: exe, Args: args, Env: vars, Doors: d}, nil
}

// The hub's files in the runtime folder, and their owner.
const (
	standingFile = "hub.json"
	claimFile    = "hub.starting"
	bookFile     = "workspaces.json"
	owner        = ModuleName
	// jsFolder is the JetStream store folder of a hub that has no Doors.Store.
	jsFolder = "jetstream"
	// folderMark is a file that the first hub makes, so the files door makes the runtime folder, private to the user.
	folderMark = "hub.folder"
	// jsMark is the same for the store folder of a hub with no Doors.Store, by the hub that has the lock.
	jsMark = jsFolder + "/.made"
	// FileBucketMax is the size of a bucket of file storage: the local notes are small (LOG1.4 L4).
	FileBucketMax = 64 << 20
	// MaxStore is what a workspace may keep on disk in the hub: its log stream and one bucket of file storage. A
	// stream and a bucket reserve their size from the account's limit, so the account holds both (LOG1.4 DV1).
	MaxStore = StreamMax + FileBucketMax
	// noLimit is what the whole hub may keep. Each workspace that the hub ever saw reserves its MaxStore, used or not:
	// with the server's own limit, which is a part of the free disk, a machine with many workspaces had no hub.
	noLimit = 1 << 62
)

func (r Real) Standing() (Standing, error) {
	var s Standing
	b, err := r.files(r.Dir).Read(standingFile)
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(b, &s)
	return s, err
}

// yieldAfter is how long a daemon waits for the lock before it gives the port of the door away. A look of a client (Starting) holds the lock for
// less.
const yieldAfter = time.Second

// youngHub is how old a hub is at most of which only its standing file tells that it was ended: until its module host knows what is open,
// nobody starts it again but the next client. The file of an older one can be from before a restart of the machine.
const youngHub = time.Minute

// diedYoung says whether the hub before this one was ended soon after its start: one that ends by itself takes its standing file away. The
// caller holds the lock, so no hub runs.
func (r Real) diedYoung() bool {
	st, err := r.Standing()
	return err == nil && r.Clock.Now().Sub(time.Unix(st.Since, 0)).Abs() < youngHub
}

// Claim takes the claim file, whose one line is the claimer's time by the clock and a new token. A claim older
// than claimStale is left behind: it is removed and taken again.
func (r Real) Claim() (bool, error) { return r.claim("") }

// handMark ends the line of the claim that a hub takes for the one that it leaves its place to.
const handMark = " handover"

func (r Real) claim(mark string) (bool, error) {
	f := r.files(r.Dir)
	mine := claimLine(r.Clock.Now(), mark)
	for range 2 {
		got, err := f.Head(claimFile, mine, owner)
		if err != nil || got == mine {
			return err == nil, err
		}
		if r.fresh(got) {
			return false, nil
		}
		if err := f.Remove(claimFile, owner); err != nil {
			return false, err
		}
	}
	return false, nil
}

// claimLine is the line of a claim that is taken at the time at.
func claimLine(at time.Time, mark string) string {
	return strconv.FormatInt(at.UnixNano(), 10) + " " + newToken() + mark
}

// fresh says whether the claim with this line still counts. One that is taken later than now is of a clock that went back since.
func (r Real) fresh(line string) bool {
	at, _, _ := strings.Cut(line, " ")
	n, err := strconv.ParseInt(at, 10, 64)
	return err == nil && r.Clock.Now().Sub(time.Unix(0, n)).Abs() <= claimStale
}

// handing says whether a hub has left its place to another one that does not stand yet.
func (r Real) handing() bool {
	b, err := r.files(r.Dir).Read(claimFile)
	line := strings.TrimSpace(string(b))
	return err == nil && strings.HasSuffix(line, handMark) && r.fresh(line)
}

// Starting says whether a hub starts now and does not stand yet: a client claimed the start, or the hub has its lock. This takes the lock for
// a moment, and a hub that wants it then tries again (waitLock).
func (r Real) Starting() bool {
	b, err := r.files(r.Dir).Read(claimFile)
	if err == nil && r.fresh(strings.TrimSpace(string(b))) {
		return true
	}
	unlock, err := lockHub(r.Lock, r.Dir)
	if err == nil {
		unlock()
	}
	return HubRuns(err)
}

// loses gives the look whether the daemon me lost its place: its standing file is gone, or is one of another hub. A daemon that cannot
// take the start claim stays: the next one could not stand either.
func (r Real) loses(me Standing) (lost func() bool) {
	if r.Stamp == nil {
		return func() bool { return false }
	}
	path := filepath.Join(r.Dir, standingFile)
	was := r.Stamp(path)
	return func() bool {
		now := r.Stamp(path)
		if now == was {
			return false
		}
		st, err := r.Standing()
		switch {
		case err == nil && st == me: // the same words in a new file
			was = now
			return false
		case errors.Is(err, sio.ErrNotFound), errors.Is(err, fs.ErrNotExist), err == nil:
			_, err = r.claim(handMark)
			return err == nil
		}
		return false // it may be there, and cannot be read
	}
}

func (r Real) Release() { _ = r.files(r.Dir).Remove(claimFile, owner) }

// Spawn starts the daemon detached, with no standard streams. The caller does not wait for it.
func (r Real) Spawn() error { return r.Process.Detached(r.Exe, r.Args, r.Env) }

// Dial connects with the token and no reconnect (quackitect's Dial): a new hub has a new port, so a client reads
// the standing file again (H9), as lasting does for a client that lives long.
func (r Real) Dial(url, token string) (Conn, error) {
	return dial(url, token, nats.Timeout(time.Second))
}

func dial(url, token string, o ...nats.Option) (Conn, error) {
	ended := make(chan struct{})
	nc, err := nats.Connect(url, append(o, nats.Token(token), nats.NoReconnect(),
		nats.ClosedHandler(func(*nats.Conn) { close(ended) }))...)
	if err != nil {
		if errors.Is(err, nats.ErrAuthorization) || strings.Contains(strings.ToLower(err.Error()), "authorization") {
			return nil, ErrUnknownToken
		}
		return nil, fmt.Errorf("dial %s: %w", url, err)
	}
	return natsConn{nc: nc, url: url, ended: ended}, nil
}

// natsConn is a Conn over a NATS connection.
type natsConn struct {
	nc    *nats.Conn
	url   string        // where its hub listens; "": a connection of the hub's own
	ended chan struct{} // closes with the connection; nil: nobody asked for it (Dial)
	// services are what the hub answers on this connection of its own; nil: a client's connection, which answers nothing.
	services *services
}

// At gives where the hub of the connection listens.
func (c natsConn) At() string { return c.url }

// Ended gives a channel that closes when the connection ended for good.
func (c natsConn) Ended() <-chan struct{} { return c.ended }

func (c natsConn) Publish(subject string, data []byte) error {
	return closed(c.nc.Publish(subject, data))
}

func (c natsConn) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	return c.subscribe(subject, fn, false)
}

func (c natsConn) Answer(e Endpoint, fn func([]byte) []byte) (func(), error) {
	if c.services == nil {
		return nil, errNoServer
	}
	stop, err := c.services.answer(c.nc, e, fn)
	if err == nil { // the server knows it now: an ask of another connection that comes next finds it
		err = c.nc.Flush()
	}
	return stop, closed(err)
}

// SubscribeEach is Subscribe with each message in a goroutine of its own.
func (c natsConn) SubscribeEach(subject string, fn func([]byte) []byte) (func(), error) {
	return c.subscribe(subject, fn, true)
}

func (c natsConn) subscribe(subject string, fn func([]byte) []byte, each bool) (func(), error) {
	stop, err := module.Subscribe(c.nc, subject, each, fn)
	return stop, closed(err)
}

func (c natsConn) Request(subject string, data []byte, timeout time.Duration) ([]byte, error) {
	if c.nc.IsClosed() {
		return nil, ErrClosed
	}
	m, err := c.nc.Request(subject, data, timeout)
	if errors.Is(err, nats.ErrNoResponders) {
		return nil, ErrNoResponders
	}
	if errors.Is(err, nats.ErrConnectionClosed) {
		return nil, errCut
	}
	if err != nil {
		return nil, err
	}
	return m.Data, nil
}

func (c natsConn) Flush() error { return closed(c.nc.Flush()) }

// closed gives err as ErrClosed when it says that the connection ended.
func closed(err error) error {
	if errors.Is(err, nats.ErrConnectionClosed) {
		return ErrClosed
	}
	return err
}

func (c natsConn) Close() { c.nc.Close() }

// Bucket opens the key-value bucket name in the connection's account, or makes it: one entry per key, in memory for
// the values and on disk for records (HUB1.5 V1, V3; LOG1.4 L4). Two callers that make it at once make the same
// bucket.
func (c natsConn) Bucket(name string, st Storage) (Bucket, error) {
	js, err := jetstream.New(c.nc)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	kv, err := js.KeyValue(ctx, name)
	if errors.Is(err, jetstream.ErrBucketNotFound) {
		if st == File {
			if _, err = js.CreateStream(ctx, recordsOf(name)); err == nil {
				kv, err = js.KeyValue(ctx, name)
			}
		} else {
			kv, err = js.CreateKeyValue(ctx, jetstream.KeyValueConfig{Bucket: name, History: 1,
				Storage: jetstream.MemoryStorage})
		}
	}
	if err != nil {
		return nil, fmt.Errorf("the bucket %s: %w", name, closed(err))
	}
	b := jsBucket{kv: kv, watches: &watches{kv: kv}, js: js}
	if st == File {
		b.records = recordsOf(name).Name
	}
	return b, nil
}

// recordsOf is the stream of the bucket name on disk: what CreateKeyValue makes, but a record can be erased. The streams
// of CreateKeyValue refuse that.
func recordsOf(name string) jetstream.StreamConfig {
	return jetstream.StreamConfig{Name: "KV_" + name, Subjects: []string{"$KV." + name + ".>"}, MaxMsgsPerSubject: 1,
		MaxBytes: FileBucketMax, MaxMsgs: -1, MaxMsgSize: -1, MaxConsumers: -1, Storage: jetstream.FileStorage,
		Replicas: 1, Duplicates: 2 * time.Minute, Discard: jetstream.DiscardNew, AllowRollup: true, AllowDirect: true}
}

// jsBucket is a Bucket in JetStream. records is the stream of a bucket on disk, "" for one in memory.
type jsBucket struct {
	kv      jetstream.KeyValue
	watches *watches
	js      jetstream.JetStream
	records string
}

// ctx gives the context of one bucket call: it waits as long as a read (wait).
func ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), wait)
}

func (b jsBucket) Get(key string) ([]byte, uint64, error) {
	c, cancel := ctx()
	defer cancel()
	e, err := b.kv.Get(c, key)
	if errors.Is(err, jetstream.ErrKeyNotFound) {
		return nil, 0, sio.ErrNoKey
	}
	if err != nil {
		return nil, 0, closed(err)
	}
	return e.Value(), e.Revision(), nil
}

func (b jsBucket) Put(key string, data []byte) (uint64, error) {
	c, cancel := ctx()
	defer cancel()
	rev, err := b.kv.Put(c, key, data)
	return rev, closed(err)
}

func (b jsBucket) Swap(key string, data []byte, rev uint64) (uint64, error) {
	c, cancel := ctx()
	defer cancel()
	write := b.kv.Update
	if rev == 0 { // no entry: also where a deleted one left its marker, which has a revision that Get does not give
		write = func(c context.Context, key string, data []byte, _ uint64) (uint64, error) {
			return b.kv.Create(c, key, data)
		}
	}
	got, err := write(c, key, data, rev)
	if errors.Is(err, jetstream.ErrKeyExists) { // the server's answer to a wrong revision
		return 0, ErrMoved
	}
	return got, closed(err)
}

func (b jsBucket) Delete(key string) error {
	c, cancel := ctx()
	defer cancel()
	if b.records != "" {
		if err := b.erase(c, key); err != nil {
			return closed(err)
		}
	}
	return closed(b.kv.Purge(c, key))
}

// erase overwrites the record under key on the disk: a purge alone leaves its text in the file of the stream until the
// server packs that file.
func (b jsBucket) erase(c context.Context, key string) error {
	e, err := b.kv.Get(c, key)
	if errors.Is(err, jetstream.ErrKeyNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	st, err := b.js.Stream(c, b.records)
	if err != nil {
		return err
	}
	if st.CachedInfo().Config.DenyDelete { // an earlier SE made it: then the purge is all that can be done
		return nil
	}
	return st.SecureDeleteMsg(c, e.Revision())
}

func (b jsBucket) Keys() ([]string, error) {
	c, cancel := ctx()
	defer cancel()
	keys, err := b.kv.Keys(c)
	if errors.Is(err, jetstream.ErrNoKeysFound) {
		return nil, nil
	}
	return keys, closed(err)
}

// Under reads the entries in one stream, not one request for each: a set can have hundreds of groups.
func (b jsBucket) Under(key string) (map[string][]byte, error) { return b.entries(key + ".*") }

func (b jsBucket) All() (map[string][]byte, error) { return b.entries(">") }

// entries reads the entries whose key matches pattern.
func (b jsBucket) entries(pattern string) (map[string][]byte, error) {
	c, cancel := ctx()
	defer cancel()
	w, err := b.kv.Watch(c, pattern, jetstream.IgnoreDeletes())
	if err != nil {
		return nil, closed(err)
	}
	defer func() { _ = w.Stop() }()
	out := map[string][]byte{}
	for {
		select {
		case e, ok := <-w.Updates():
			if !ok { // the connection closed: what came so far is a part of the set
				return nil, fmt.Errorf("the entries of %s were read in part: %w", pattern, ErrClosed)
			}
			if e == nil { // each entry of the start was given
				return out, nil
			}
			out[e.Key()] = e.Value()
		case <-c.Done():
			return nil, c.Err()
		}
	}
}

// Stream opens the stream name in the connection's account on subjects, or makes it: file storage, the oldest entries
// go past the limits, no age limit (LOG1.4 L1).
func (c natsConn) Stream(name string, subjects []string, l StreamLimits) (Stream, error) {
	js, err := jetstream.New(c.nc)
	if err != nil {
		return nil, err
	}
	cx, cancel := ctx()
	defer cancel()
	st, err := js.CreateOrUpdateStream(cx, jetstream.StreamConfig{Name: name, Subjects: subjects, Storage: jetstream.FileStorage,
		Retention: jetstream.LimitsPolicy, Discard: jetstream.DiscardOld, MaxBytes: cmp.Or(l.MaxBytes, -1)})
	if err != nil {
		return nil, fmt.Errorf("the stream %s: %w", name, closed(err))
	}
	return jsStream{js: js, st: st}, nil
}

// jsStream is a Stream in JetStream.
type jsStream struct {
	js jetstream.JetStream
	st jetstream.Stream
}

func (s jsStream) Append(subject, data string) (uint64, error) {
	c, cancel := ctx()
	defer cancel()
	if s.js.Conn().IsClosed() {
		return 0, ErrClosed
	}
	ack, err := s.js.Publish(c, subject, []byte(data))
	if errors.Is(err, nats.ErrConnectionClosed) {
		return 0, errCut // the line may be in the log: it is not written again
	}
	if err != nil {
		return 0, err
	}
	return ack.Sequence, nil
}

// Read reads with an ordered consumer filtered on subject, up to the last entry of the subject at the ask (LOG1.4 L3).
func (s jsStream) Read(subject string, fn func(string) error) error {
	c, cancel := ctx()
	defer cancel()
	last, err := s.st.GetLastMsgForSubject(c, subject)
	if errors.Is(err, jetstream.ErrMsgNotFound) {
		return nil
	}
	if err != nil {
		return closed(err)
	}
	cons, err := s.st.OrderedConsumer(c, jetstream.OrderedConsumerConfig{FilterSubjects: []string{subject},
		DeliverPolicy: jetstream.DeliverAllPolicy})
	if err != nil {
		return closed(err)
	}
	for {
		m, err := cons.Next(jetstream.FetchMaxWait(wait))
		if err != nil {
			return closed(err)
		}
		meta, err := m.Metadata()
		if err != nil {
			return err
		}
		if err := fn(string(m.Data())); err != nil {
			return err
		}
		if meta.Sequence.Stream >= last.Sequence {
			return nil
		}
	}
}
