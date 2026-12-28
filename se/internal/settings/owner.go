package settings

// This file is the owner of settings/effective: the one writer of it in a running SE. It keeps nothing of its own: the
// project layer is se.yaml and the chat layers are the files of .se/sessions/, so a hand edit, a set and a new daemon
// all give the same answer.

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
)

// FindingsName is the member of the findings family that holds the settings which are not in force.
const FindingsName = "findings/settings"

// RuleNotInForce is the rule of a value in a settings file that SE does not apply.
const RuleNotInForce = string(errid.SettingsNotInForce)

// NoMark says what a project with no mark adds: the finding of the owner, and the line at the start of a session.
func NoMark() *msg.Refusal {
	return msg.Refuse(errid.SettingsNoMark, ProjectFile+" has no key project:, the mark of an SE project; SE still checks here",
		"an SE project has the key project: in "+ProjectFile, "run se new here: it adds the key")
}

// The values the parameters come from.
const (
	manifestsName = "registry/manifests"
	installName   = "install/record"
)

// filesName tells of each change of a project file. A hand edit reaches the owner with it.
const filesName = "files/changed"

// Pace is how often the owner looks at the settings files with no word of a change: where nothing follows the files, and
// for the files of the chats, which are no project files. Who needs the settings as they are now does not wait for it:
// the sentinel calls Follow, and a request asks cfg/get, which looks too.
const Pace = time.Minute

// again is how soon the owner tries a failed look again.
const again = time.Second

// chats is the folder of the chat layers: <chat>.yaml.
const chats = ".se/sessions/"

// ChatFile is the file of the chat layer, or "" when the chat names no file.
func ChatFile(chat string) string {
	if chat == "" || chat == "." || chat == ".." || strings.ContainsAny(chat, `/\`) {
		return ""
	}
	return chats + chat + ".yaml"
}

// Service is the owner: it writes settings/effective of one workspace and answers cfg/get, cfg/set and cfg/undo there.
type Service struct {
	Port  sio.HubPort
	Files sio.Files
	// Elsewhere says that a key has a reader of se.yaml of its own, so it is no unknown key. nil: none has.
	Elsewhere func(key string) bool
	// Words holds what the person typed in each chat. An agent's set applies only when they ask for exactly it. nil: no
	// set of an agent applies.
	Words *Words
	// InRepo says whether the project lies in a repository; nil: it does. In none SE keeps no record: it writes nothing there (C13).
	InRepo func() bool
	// Top is the real top folder of the project, for the words of a person.
	Top string

	mu    sync.Mutex
	last  string                     // the files of the last write; "" writes at the next look
	seen  map[string]map[string]seen // the values of each settings file at the last look; none yet for one that is missing
	clock sio.Clock                  // the time of a record

	changing sync.Mutex // one change at a time: what a command looked at holds until it wrote

	wallsOnce sync.Once
	walls     []string // Walls, once

	yesMu sync.Mutex
	yes   yeses // the values of the walls with a yes; nil: not read yet

	once   sync.Once // the manifests built into se (builtin)
	own    []*msg.Item
	ownErr error
	// Builtin gives the manifests built into SE to a caller that has them. nil: the owner reads them, once.
	Builtin func() ([]*msg.Item, error)
}

// layers are the settings of the workspace as its files hold them now.
type layers struct {
	params  []Param
	es      []errid.Entry // the register: the errors and the rules of the manifests
	project map[string]Entry
	chats   map[string][]Override
	probs   []*msg.Refusal
	held    map[string]map[string]any // the walls that wait, by place ("" the project) and key, with the value that holds (walls.go)
	wanted  []waiting
	next    yeses
}

// Serve writes the value, answers cfg/get and cfg/set, and follows the files until stop: a look after each word of a
// change, and one each Pace on the clock c.
func (o *Service) Serve(c sio.Clock) (stop func(), err error) {
	var stops []func()
	done := make(chan struct{})
	stop = func() {
		close(done)
		for _, s := range stops {
			s()
		}
	}
	o.clock = c
	next := pace(o.Follow())
	renew := func(r *msg.Request) ([]msg.Message, error) {
		a, err := o.renew(r)
		return []msg.Message{a}, err
	}
	for name, fn := range map[string]func(*msg.Request) ([]msg.Message, error){GetName: o.get, SetName: o.set, UndoName: o.undo, RenewName: renew} {
		s, err := o.Port.Answer(name, func(ask msg.Message) ([]msg.Message, error) {
			r, ok := ask.(*msg.Request)
			if !ok {
				return nil, msg.Refuse(errid.MsgType, name+" got no request", "a request message", "send a request")
			}
			return fn(r)
		})
		if err != nil {
			stop()
			return func() {}, err
		}
		stops = append(stops, s)
	}
	for _, name := range []string{manifestsName, installName} { // a component adds or takes away parameters
		s, err := o.Port.Watch(name, func(sio.Value) {
			o.mu.Lock()
			o.last = ""
			o.mu.Unlock()
			_ = o.Follow()
		})
		if err != nil {
			stop()
			return func() {}, err
		}
		stops = append(stops, s)
	}
	s, err := o.Port.Watch(filesName, func(sio.Value) { _ = o.Follow() })
	if err != nil {
		stop()
		return func() {}, err
	}
	stops = append(stops, s)
	go func() {
		for {
			select {
			case <-done:
				return
			case <-c.After(next):
				next = pace(o.Follow())
			}
		}
	}()
	return stop, nil
}

// pace gives how long after a look that gave err the next one comes.
func pace(err error) time.Duration {
	if err != nil {
		return again
	}
	return Pace
}

// Follow writes settings/effective again when a settings file changed since the last write. A reader that calls it
// first gets each setting as the person last made it.
func (o *Service) Follow() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	files := o.files()
	sum := sha256.New()
	for _, f := range files {
		sum.Write([]byte(f.path + "\x00" + string(f.data) + "\x00"))
		if f.err != nil {
			sum.Write([]byte(f.err.Error()))
		}
	}
	now := hex.EncodeToString(sum.Sum(nil))
	if now == o.last {
		return nil
	}
	kept := o.InRepo == nil || o.InRepo()
	if kept {
		o.notice(files)
	}
	l, err := o.layers(files)
	if err != nil {
		return err
	}
	if len(files) > 0 && kept {
		o.yesMu.Lock()
		o.keep(&l)
		o.yesMu.Unlock()
	}
	ss, probs := l.effective()
	ms := make([]msg.Message, len(ss))
	for i, s := range ss {
		ms[i] = s
	}
	if err := o.Port.Write(Name, ms...); err != nil {
		return err
	}
	found := notInForce(probs)
	if len(files) > 0 && files[0].err == nil && sio.MarkOf(files[0].data) == sio.Unmarked {
		found = append(found, finding(errid.SettingsNoMark.String(), NoMark()))
	}
	found = slices.DeleteFunc(found, func(m msg.Message) bool {
		f := m.(*msg.Finding)
		level, on := api.LevelOf(sio.Value{Messages: ms}, f.Rule, f.Severity)
		f.Severity = level
		return !on
	})
	if err := o.Port.Write(FindingsName, found...); err != nil {
		return err
	}
	o.last = now
	return nil
}

// file is a settings file as it is on disk; err is set when it is there and cannot be read.
type file struct {
	path, chat string
	data       []byte
	err        error
}

// files reads se.yaml, then each chat layer. A folder that is no SE project has no settings files (C13).
func (o *Service) files() []file {
	read := func(p, chat string) (file, bool) {
		b, err := o.Files.Read(p)
		return file{p, chat, b, err}, !errors.Is(err, sio.ErrNotFound)
	}
	f, ok := read(ProjectFile, "")
	if !ok || f.err == nil && sio.MarkOf(f.data) == sio.Foreign {
		return nil
	}
	out := []file{f}
	names, err := o.Files.List(chats)
	if err != nil && !errors.Is(err, sio.ErrNotFound) { // no folder: no chat has a setting
		out = append(out, file{path: chats, err: err})
	}
	slices.Sort(names)
	for _, n := range names {
		if chat, ok := strings.CutSuffix(n, ".yaml"); ok {
			if f, ok := read(chats+n, chat); ok {
				out = append(out, f)
			}
		}
	}
	return out
}

// builtin gives the manifests built into se. They do not change, and a call of the sentinel waits for the owner's read:
// so it loads them once.
func (o *Service) builtin() ([]*msg.Item, error) {
	if o.Builtin != nil {
		return o.Builtin()
	}
	o.once.Do(func() { o.own, o.ownErr = resolve.Value(resolve.Builtin()) })
	return o.own, o.ownErr
}

// layers reads the registered parameters and the values of the files.
func (o *Service) layers(files []file) (layers, error) {
	l := layers{project: map[string]Entry{}, chats: map[string][]Override{}}
	manifests, err := o.Port.Read(manifestsName)
	if err != nil {
		return l, err
	}
	if !manifests.Provided { // no component adds a manifest: SE's own hold every parameter
		items, err := o.builtin()
		if err != nil {
			return l, err
		}
		manifests.Messages = nil
		for _, it := range items {
			manifests.Messages = append(manifests.Messages, it)
		}
	}
	install, err := o.Port.Read(installName)
	if err != nil {
		return l, err
	}
	if l.params, err = Params(manifests, install); err != nil {
		return l, err
	}
	if l.es, err = register(manifests); err != nil {
		return l, err
	}
	for _, f := range files {
		if f.err != nil {
			l.probs = append(l.probs, msg.Refuse(errid.SettingsFileUnreadable, f.path+" cannot be read: "+f.err.Error(),
				f.path+" is readable", "check the file's rights; until then the layer below applies"))
			continue
		}
		es, probs := parse(f.path, f.data)
		l.probs = append(l.probs, probs...)
		for k, e := range es {
			if o.Elsewhere != nil && o.Elsewhere(k) && !slices.ContainsFunc(l.params, func(p Param) bool { return p.Key == k }) {
				continue
			}
			if f.chat == "" {
				l.project[k] = e
			} else {
				l.chats[f.chat] = append(l.chats[f.chat], Override{Key: k, Value: e.Value, By: e.By, Why: e.Why, At: e.At})
			}
		}
	}
	if len(files) > 0 {
		o.hold(&l)
	}
	return l, nil
}

// in gives the settings in force in the chat; "" is the project with no chat.
func (l layers) in(chat string) ([]*msg.Settings, []*msg.Refusal) {
	ss, probs := Resolve(l.params, l.es, maps.Clone(l.project), l.chats[chat])
	for _, s := range ss {
		v, ok := l.held[chat][s.Key]
		source := FromSession
		if !ok && s.Source != FromSession {
			v, ok = l.held[""][s.Key]
			source = FromProject
		}
		if chat == "" {
			source = FromProject
		}
		if ok {
			s.Value, s.Source, s.By, s.Why = v, source, "se", "a weaker value waits for the person"
		}
	}
	return ss, probs
}

// effective gives settings/effective and the values that are not in force: the settings of the project, then the values
// of each chat, with their session.
func (l layers) effective() ([]*msg.Settings, []*msg.Refusal) {
	out, probs := l.in("")
	probs = append(slices.Clone(l.probs), probs...)
	for _, w := range l.wanted {
		if w.place == "" || l.chats[w.place] != nil { // a chat whose file is gone may have ended
			probs = append(probs, w.refusal())
		}
	}
	for _, chat := range places(l.held) {
		if chat == "" || l.chats[chat] != nil {
			continue
		}
		ss, _ := l.in(chat)
		for _, s := range ss {
			if _, ok := l.held[chat][s.Key]; ok {
				s.Session = chat
				out = append(out, s)
			}
		}
	}
	for _, chat := range sorted(l.chats) {
		only := l
		only.project = nil
		only.held = map[string]map[string]any{chat: l.held[chat]}
		ss, more := only.in(chat)
		for _, p := range more {
			p.Cause = ChatFile(chat) + ": " + p.Cause
		}
		probs = append(probs, more...)
		for _, s := range ss {
			if s.Source == FromSession {
				s.Session = chat
				out = append(out, s)
			}
		}
	}
	return out, probs
}

// InForce gives the settings of a value of settings/effective that are in force in the chat, by key; "" is the project
// with no chat. A message of another type is refused with Q5.
func InForce(v sio.Value, chat string) (map[string]*msg.Settings, error) {
	out := map[string]*msg.Settings{}
	for _, m := range v.Messages {
		s, ok := m.(*msg.Settings)
		if !ok {
			return nil, msg.Refuse(errid.MsgType, Name+" holds a "+msg.NameOf(m)+", not a settings message",
				Name+" holds settings", "fix the writer of "+Name)
		}
		if s.Session == "" || s.Session == chat { // a chat's own values come after the project's
			out[s.Key] = s
		}
	}
	return out, nil
}

// notInForce gives one finding per value that SE does not apply: a setting is there, and it has no effect.
func notInForce(probs []*msg.Refusal) []msg.Message {
	out := []msg.Message{}
	seen := map[string]bool{}
	for _, p := range probs {
		f := finding(RuleNotInForce, p)
		if seen[f.ID] {
			continue
		}
		seen[f.ID] = true
		out = append(out, f)
	}
	return out
}

// finding gives the finding of the rule at se.yaml for the problem p.
func finding(rule string, p *msg.Refusal) *msg.Finding {
	sum := sha256.Sum256([]byte(p.Cause))
	return &msg.Finding{Type: "finding", V: msg.Version("finding"), ID: rule + "@" + ProjectFile + "#" + hex.EncodeToString(sum[:4]),
		Rule: rule, Severity: "warning", Path: ProjectFile, Cause: p.Cause, Expectation: p.Expectation,
		Remedy: cmp.Or(p.Remedy, "fix "+ProjectFile), Link: "se help " + rule}
}
