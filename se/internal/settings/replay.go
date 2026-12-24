package settings

import (
	"errors"
	"path"

	sio "se/internal/io"
	"se/internal/msg"
)

// Replay gives the settings file of a chat that has none yet, as the changes rs of its session leave it, one after the other: each as
// cfg/set and cfg/reset make it, with every key, pattern, filter and component that the owner knows on the port p. It writes no file,
// no value and no log. refused holds the changes that are refused now, by their place in rs.
func Replay(p sio.HubPort, f sio.Files, rs []*msg.Request) (b []byte, refused map[int]error, err error) {
	if len(rs) == 0 {
		return nil, nil, nil
	}
	chat := &oneChat{Files: f, path: ChatFile(rs[0].Session)}
	o := &Service{Port: silent{p}, Files: chat}
	if _, err := o.layers(o.files()); err != nil { // the hub has no answer: that says nothing of the changes
		return nil, nil, err
	}
	refused = map[int]error{}
	for i, r := range rs {
		if _, err := o.set(r); err != nil {
			refused[i] = err
		}
	}
	return chat.data, refused, nil
}

// silent is a port that reads, and tells nobody of a change.
type silent struct{ sio.HubPort }

func (silent) Write(string, ...msg.Message) error              { return nil }
func (silent) Call(string, msg.Message) ([]msg.Message, error) { return nil, nil }

// oneChat is the files of the project with one settings file of a chat, which it keeps for itself.
type oneChat struct {
	sio.Files
	path string
	data []byte
}

func (f *oneChat) Read(p string) ([]byte, error) {
	switch {
	case p != f.path:
		return f.Files.Read(p)
	case f.data == nil:
		return nil, sio.ErrNotFound
	}
	return f.data, nil
}

func (f *oneChat) List(dir string) ([]string, error) {
	if dir != Chats {
		return f.Files.List(dir)
	}
	return []string{path.Base(f.path)}, nil
}

// Write writes nothing: the record of the changes is no part of the text.
func (f *oneChat) Write(string, []byte, string) error { return nil }

func (f *oneChat) Update(p, _ string, change func([]byte) ([]byte, error)) error {
	if p != f.path {
		return errors.New("a chat's own change writes no " + p)
	}
	b, err := change(f.data)
	if err == nil && b != nil {
		f.data = b
	}
	return err
}
