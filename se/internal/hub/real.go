package hub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	sio "se/internal/io"
)

// Real is the real machine: the runtime folder Dir, and the daemon's command (Exe with Args and Env). The hub is no
// door (DEC-U63): it reaches the files, the processes and the clock through Doors. The standing file and the claim
// are ported from quackitect (door.go claims, main.go standingOf) through SP1's probe.
type Real struct {
	Dir  string
	Exe  string
	Args []string
	Env  []string
	// Follow makes a long-lived client (a module, the language server) follow a restarted hub to its new port: it
	// reconnects, and each dial reads the standing file again (HUB1.7 C9). A hook and a short se call leave it off:
	// they must fail within their wait (DEC-U84).
	Follow bool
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
	// Redial gives the dialer of a following client: each dial goes to the URL that url gives then (programs.Redial,
	// HUB1.7 C9).
	Redial func(url func() (string, error)) nats.CustomDialer
	// Program gives the stamp of the daemon's program file (programs.StampOf): "" when the file is gone; nil:
	// the daemon does not follow its program (HUB1.10).
	Program func() string
	// Runs is the stamp of the build that this process runs (programs.Process.Stamp): the file can be a newer one from the
	// first moment on.
	Runs string
	// Folder gives the folder dir as a read-only file system (files.Folder); nil: nothing is installed.
	Folder func(dir string) fs.FS
	// Stamp gives the stamp of the top folder of a workspace: another one when the folder is another one, or when it
	// becomes or stops being an SE project; "" when it is gone. nil: the daemon does not follow the folders.
	Stamp func(top string) string
	// ModuleHost is the command of the module host, its program and first arguments (MOD1.9.2 H3);
	// the hub adds the installed modules whose parts it runs (MOD1.11). None: the
	// daemon starts no module host.
	ModuleHost []string
	// Env is the environment that the daemon gives its parts (Host.Env).
	Env map[string]string
	// Store is the absolute JetStream store folder, <state>/se/hub/jetstream (LOG1.4 L5): it holds the log and the
	// local notes, so it is not emptied. "": the folder jetstream in the runtime folder.
	Store string
	// Left is what the last daemon left to this one, and at a handover what this one leaves to the next (HandsOver).
	// nil: the daemon takes and leaves nothing.
	Left *Left
}

// files gives the files module of the runtime folder dir; the hub owns its files.
func (d Doors) files(dir string) sio.Files {
	return d.Files(dir, map[string]string{folderMark: owner, standingFile: owner, claimFile: owner, bookFile: owner,
		jsFolder + "/": owner})
}

// folder reads the folder dir, outside the runtime folder, as a read-only file system: the installed module folders
// (MOD1.11). A test gives its own; the real door is the files module's Folder; none gives an empty folder.
func (d Doors) folder(dir string) fs.FS {
	if d.Folder != nil {
		return d.Folder(dir)
	}
	return noFolder{}
}

// noFolder is the folder of a hub with no door for folders: nothing is installed.
type noFolder struct{}

func (noFolder) Open(string) (fs.File, error) { return nil, fs.ErrNotExist }

// ForSE gives the real machine of the se binary: the runtime folder dir (see Dir), and `se hub` as the daemon.
func ForSE(dir string, env map[string]string, d Doors) (Real, error) {
	exe, err := d.Process.Exe()
	if err != nil {
		return Real{}, err
	}
	var vars []string
	for k, v := range env {
		vars = append(vars, k+"="+v)
	}
	return Real{Dir: dir, Exe: exe, Args: []string{"hub"}, Env: vars, Doors: d}, nil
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
	// StreamMax is the size of the log stream of a workspace: 1 GB (LOG1.4 L1).
	StreamMax = 1 << 30
	// FileBucketMax is the size of a bucket of file storage: the local notes are small (LOG1.4 L4).
	FileBucketMax = 64 << 20
	// MaxStore is what a workspace may keep on disk in the hub: its log stream and one bucket of file storage. A
	// stream and a bucket reserve their size from the account's limit, so the account holds both (LOG1.4 DV1).
	MaxStore = StreamMax + FileBucketMax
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

// Claim takes the claim file, whose one line is the claimer's time by the clock and a new token. A claim older
// than claimStale is left behind: it is removed and taken again.
func (r Real) Claim() (bool, error) { return r.claim("") }

// handMark ends the line of the claim that a hub takes for the one that it leaves its place to.
const handMark = " handover"

func (r Real) claim(mark string) (bool, error) {
	f := r.files(r.Dir)
	mine := strconv.FormatInt(r.Clock.Now().UnixNano(), 10) + " " + newToken() + mark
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

// fresh says whether the claim with this line still counts.
func (r Real) fresh(line string) bool {
	at, _, _ := strings.Cut(line, " ")
	n, err := strconv.ParseInt(at, 10, 64)
	return err == nil && r.Clock.Now().Sub(time.Unix(0, n)) <= claimStale
}

// handing says whether a hub has left its place to another one that does not stand yet.
func (r Real) handing() bool {
	b, err := r.files(r.Dir).Read(claimFile)
	line := strings.TrimSpace(string(b))
	return err == nil && strings.HasSuffix(line, handMark) && r.fresh(line)
}

func (r Real) Release() { _ = r.files(r.Dir).Remove(claimFile, owner) }

// Spawn starts the daemon detached, with no standard streams. The caller does not wait for it.
func (r Real) Spawn() error { return r.Process.Detached(r.Exe, r.Args, r.Env) }

// Dial connects with the token and no reconnect (quackitect's Dial): a new hub has a new port, so a client reads
// the standing file again (H9).
func (r Real) Dial(url, token string) (Conn, error) {
	hooks := &reconnects{}
	opts := []nats.Option{nats.Token(token), nats.NoReconnect(), nats.Timeout(time.Second)}
	if r.Follow {
		opts = []nats.Option{nats.Token(token), nats.Timeout(time.Second), nats.SetCustomDialer(r.follower()),
			nats.MaxReconnects(-1), nats.ReconnectWait(20 * time.Millisecond), nats.ReconnectJitter(0, 0),
			nats.ReconnectHandler(func(*nats.Conn) { hooks.run() })}
	}
	nc, err := nats.Connect(url, opts...)
	if err != nil {
		if errors.Is(err, nats.ErrAuthorization) || strings.Contains(strings.ToLower(err.Error()), "authorization") {
			return nil, ErrUnknownToken
		}
		return nil, fmt.Errorf("dial %s: %w", url, err)
	}
	return natsConn{nc, hooks}, nil
}

// follower gives the dialer of a client that follows a restarted hub: each dial goes to the address that the
// standing file names now, whatever address the client asks for, as a restarted hub listens on a new port (C9). The
// dial itself is the programs door's (DEC-U63).
func (r Real) follower() nats.CustomDialer {
	return r.Redial(func() (string, error) {
		st, err := r.Standing()
		return st.URL, err
	})
}

// reconnects are the functions a Conn runs after each reconnect.
type reconnects struct {
	mu  sync.Mutex
	fns []func()
}

func (h *reconnects) add(fn func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.fns = append(h.fns, fn)
}

func (h *reconnects) run() {
	h.mu.Lock()
	fns := append([]func(){}, h.fns...)
	h.mu.Unlock()
	for _, fn := range fns {
		go fn() // not in the client's own callback goroutine: fn sends requests
	}
}

// natsConn is a Conn over a NATS connection.
type natsConn struct {
	nc    *nats.Conn
	hooks *reconnects
}

// onReconnect runs fn after each reconnect of a following connection.
func (c natsConn) onReconnect(fn func()) {
	if c.hooks != nil {
		c.hooks.add(fn)
	}
}

func (c natsConn) Publish(subject string, data []byte) error {
	return closed(c.nc.Publish(subject, data))
}

func (c natsConn) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	return c.subscribe(subject, "", fn, false)
}

// answerers is the queue group of the responders: the hub gives each request to one member.
const answerers = "answer"

func (c natsConn) Answer(subject string, fn func([]byte) []byte) (func(), error) {
	return c.subscribe(subject, answerers, fn, false)
}

// answerEach is Answer with each message in a goroutine of its own (the supervisor's forward, S11).
func (c natsConn) answerEach(subject string, fn func([]byte) []byte) (func(), error) {
	return c.subscribe(subject, answerers, fn, true)
}

// subscribe gives fn the messages on subject; the members of a queue group that is not "" share them.
func (c natsConn) subscribe(subject, group string, fn func([]byte) []byte, each bool) (func(), error) {
	answer := func(m *nats.Msg) {
		if r := fn(m.Data); r != nil && m.Reply != "" {
			_ = m.Respond(r)
		}
	}
	s, err := c.nc.QueueSubscribe(subject, group, func(m *nats.Msg) {
		if each {
			go answer(m)
		} else {
			answer(m)
		}
	})
	if err != nil {
		return nil, closed(err)
	}
	return func() { _ = s.Unsubscribe() }, nil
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
	if st == File {
		return jsBucket{kv: kv, js: js, records: recordsOf(name).Name}, nil
	}
	return jsBucket{kv: kv}, nil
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
		return nil, 0, ErrNoKey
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
	got, err := b.kv.Update(c, key, data, rev)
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

// Watch watches key for the puts after the watch began (V7, HUB1.13). It notes the key's revision first, then takes
// the key's last value and its updates, and delivers each put of a higher revision. So a write right after Watch
// returns is never lost, and the value from before the watch is not delivered. Puts reach fn in order, from one
// goroutine; writes close together may reach it as one, the last. A delete or a purge does not reach it.
// Its context lives until stop: the ordered consumer uses it again when it resets.
func (b jsBucket) Watch(key string, fn func([]byte)) (func(), error) {
	c, cancel := context.WithCancel(context.Background())
	var start uint64
	if e, err := b.kv.Get(c, key); err == nil {
		start = e.Revision()
	} else if !errors.Is(err, jetstream.ErrKeyNotFound) {
		cancel()
		return nil, closed(err)
	}
	w, err := b.kv.Watch(c, key)
	if err != nil {
		cancel()
		return nil, closed(err)
	}
	go func() {
		for e := range w.Updates() {
			if e != nil && fresh(start, e.Revision(), e.Operation() == jetstream.KeyValuePut) {
				fn(e.Value())
			}
		}
	}()
	return func() { _ = w.Stop(); cancel() }, nil
}

// fresh says whether a watch delivers an entry: a put whose revision is above start, the revision the key had when
// the watch began (HUB1.13).
func fresh(start, rev uint64, put bool) bool { return put && rev > start }

// Stream opens the stream name in the connection's account on subjects, or makes it: file storage, the oldest entries
// go past the limits, no age limit (LOG1.4 L1).
func (c natsConn) Stream(name string, subjects []string, l StreamLimits) (Stream, error) {
	js, err := jetstream.New(c.nc)
	if err != nil {
		return nil, err
	}
	cx, cancel := ctx()
	defer cancel()
	cfg := jetstream.StreamConfig{Name: name, Subjects: subjects, Storage: jetstream.FileStorage,
		Retention: jetstream.LimitsPolicy, Discard: jetstream.DiscardOld, MaxBytes: -1}
	if l.MaxBytes > 0 {
		cfg.MaxBytes = l.MaxBytes
	}
	st, err := js.CreateOrUpdateStream(cx, cfg)
	if err != nil {
		return nil, fmt.Errorf("the stream %s: %w", name, err)
	}
	return jsStream{js: js, st: st, name: name}, nil
}

// jsStream is a Stream in JetStream.
type jsStream struct {
	js   jetstream.JetStream
	st   jetstream.Stream
	name string
}

func (s jsStream) Append(subject, data string) (uint64, error) {
	c, cancel := ctx()
	defer cancel()
	ack, err := s.js.Publish(c, subject, []byte(data))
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
		return err
	}
	cons, err := s.st.OrderedConsumer(c, jetstream.OrderedConsumerConfig{FilterSubjects: []string{subject},
		DeliverPolicy: jetstream.DeliverAllPolicy})
	if err != nil {
		return err
	}
	for {
		m, err := cons.Next(jetstream.FetchMaxWait(wait))
		if err != nil {
			return err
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
