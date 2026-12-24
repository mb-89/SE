package items

// This file holds the questions to the index: the names, the answers, and the ask over the hub. So no other element reads
// the project's files for its IDs, and none watches a file itself.

import (
	"encoding/json"
	"time"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
)

// The requests that the index answers, and the values that it writes (contracts.cue).
const (
	GetName          = "items/get"
	PutName          = "items/put"
	QueryName        = "items/query"        // the items that a filter matches
	RequirementsName = "items/requirements" // the requirements that a filter matches, for a person: se requirements
	FindingsName     = "findings/items"
	ChangedName      = "items/changed" // the items that changed on disk
	// IDsName is the request that says which IDs the project holds.
	IDsName = "items/ids"
	// SinceName is the request for the changes after a mark.
	SinceName = "files/since"
	// FilesName is the value that holds the mark of the last change.
	FilesName = "files/changed"
	// FieldMark is the mark in the value of FilesName.
	FieldMark = "mark"
)

// Window is the time from the first event of a burst of changed files to its read. It groups an editor's save and a checkout
// into one derive, and leaves the rest of Q21.d's second for the read and the derive.
const Window = 100 * time.Millisecond

// IDs is the answer of items/ids.
type IDs struct {
	Known []string            `json:"known"`           // the IDs that the project holds, sorted
	Twice map[string][]string `json:"twice"`           // an ID in its normal form -> the paths of the items that name it, when they are two or more
	Kinds []string            `json:"kinds"`           // the letters of the IDs asked for (Letters) that an ID of the project has too, sorted
	Items int                 `json:"all"`             // how many items the project holds
	Used  []string            `json:"used,omitempty"`  // with a prefix: those of the IDs, in their normal form, that the working tree uses or used
	Count int                 `json:"count,omitempty"` // with a prefix: how many IDs of the prefix the working tree uses or used
}

// Changes is the answer of files/since.
type Changes struct {
	Mark  string   `json:"mark"`            // the last change: name it in the next ask
	Paths []string `json:"paths"`           // the files that changed, came or went; a file of a lost event may have its old bytes
	IDs   []string `json:"ids"`             // the IDs that came or went
	Twice []string `json:"twice"`           // the IDs, in their normal form, whose items changed while two or more name them
	All   bool     `json:"all"`             // the paths are too many to name: each file may have changed
	New   bool     `json:"new"`             // the index does not know the mark: nothing that was known before holds
	Files []byte   `json:"files,omitempty"` // the bytes of these files, for files.Learn: the asker opens none of them again
}

// AskIDs asks items/ids on the hub h, as the element by, which of ids the project holds and which two items name.
func AskIDs(h sio.Hub, by string, ids []string) (IDs, error) {
	return AskRecord[IDs](h, by, "se", IDsName, map[string]any{"ids": append([]string{}, ids...)})
}

// AskItems asks items/ids on the hub h, as the element by, how many items the project holds.
func AskItems(h sio.Hub, by string) (int, error) {
	f, err := AskIDs(h, by, nil)
	return f.Items, err
}

// AskUsed asks items/ids on the hub h, as the element by, which of ids are in use, and how many IDs of the prefix are.
func AskUsed(h sio.Hub, by, prefix string, ids []string) (used []string, count int, err error) {
	f, err := AskRecord[IDs](h, by, "se", IDsName, map[string]any{"prefix": prefix, "ids": ids})
	return f.Used, f.Count, err
}

// Record gives v as the answer of the request name: an item whose fields are those of v.
func Record(name string, v any) ([]msg.Message, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	fields := map[string]any{}
	if err := json.Unmarshal(b, &fields); err != nil {
		return nil, err
	}
	return []msg.Message{&msg.Item{Path: name, Hash: HashOf(b), Fields: fields}}, nil
}

// AskRecord asks the request name on the hub h, as the element by in the session, and gives the answer that a Record made.
func AskRecord[T any](h sio.Hub, by, session, name string, args map[string]any) (v T, err error) {
	if h == nil {
		return v, msg.Refuse(errid.HubNone, "this run has no hub", name+" is answered on the hub", "run the command with the se binary, which starts the hub")
	}
	p, err := h.Port(by)
	if err != nil {
		return v, err
	}
	return AskPort[T](p, session, name, args)
}

// AskPort is AskRecord on a port that the element holds.
func AskPort[T any](p sio.HubPort, session, name string, args map[string]any) (v T, err error) {
	ms, err := p.Call(name, &msg.Request{Kind: name, Args: args, Actor: "agent", Session: session})
	if err != nil {
		return v, err
	}
	if len(ms) != 1 {
		return v, msg.Refuse(errid.HubUnanswered, name+" gave no answer", "one item", "run the command again")
	}
	it, ok := ms[0].(*msg.Item)
	if !ok {
		return v, msg.Refuse(errid.MsgType, name+" gave a "+msg.NameOf(ms[0]), "an item", "run the command again")
	}
	b, err := json.Marshal(it.Fields)
	if err == nil {
		err = json.Unmarshal(b, &v)
	}
	return v, err
}
