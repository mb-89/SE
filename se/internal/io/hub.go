package io

import (
	"errors"

	"se/internal/msg"
)

// The variables that tie a program to a person's hub.
const (
	HubTokenEnv     = "SE_WORKSPACE_TOKEN" // the token of the workspace
	HubWorkspaceEnv = "SE_WORKSPACE"       // its name
	HubDirEnv       = "SE_HUB_DIR"         // the runtime folder of the hub
)

// Hub is the machine's hub door (HUB1 D4). It opens the port of an element instance, by the instance's name in
// the wiring.
type Hub interface {
	Port(instance string) (HubPort, error)
	// Close ends the connection to the hub. The values this process writes are then no longer read.
	Close()
}

// RecordNames name what a module keeps on the disk of the hub in one workspace, past a stopped hub (LOG1.4): a bucket of
// entries by key, and a stream of lines on Subjects, whose oldest lines go past MaxBytes.
type RecordNames struct {
	Bucket   string   `json:"bucket,omitempty"`
	Stream   string   `json:"stream,omitempty"`
	Subjects []string `json:"subjects,omitempty"`
	MaxBytes int64    `json:"maxBytes,omitempty"`
}

// Recorder is a Hub that keeps records for a module. The hub of a workspace that the daemon opened is one, in the daemon
// and in the programs that run parts.
type Recorder interface {
	// Bucket opens the bucket of n, or makes it. instance is the module that asks.
	Bucket(instance string, n RecordNames) (Bucket, error)
	// Stream opens the stream of n, or makes it.
	Stream(instance string, n RecordNames) (Stream, error)
}

// Bucket holds entries by key. A write gives the number of the entry.
type Bucket interface {
	Get(key string) (data []byte, revision uint64, err error) // ErrNoKey: there is none
	Put(key string, data []byte) (revision uint64, err error)
	Delete(key string) error
	Keys() ([]string, error)
}

// Stream is an ordered record of lines, each on a subject.
type Stream interface {
	// Append adds data on subject, waits until the hub keeps it, and gives its number.
	Append(subject, data string) (seq uint64, err error)
	// Read calls fn with each line on subject that the stream holds now, in order. An error of fn ends the read with it.
	Read(subject string, fn func(data string) error) error
}

// ErrNoKey is the error of Bucket.Get for a key that the bucket does not hold.
var ErrNoKey = errors.New("the bucket holds no such key")

// HubPort is one element instance's port on the hub. It works by standard name (contracts.cue); the wiring decides
// what the instance may do with each name. Every refusal is a *msg.Refusal.
type HubPort interface {
	// Write makes ms the value of name. Only the one writer of name writes; ms have the name's type. A write equal to
	// the value now is not published.
	Write(name string, ms ...msg.Message) error
	// Change gives fn the members of the groups of the set name and makes the members that fn gives theirs. It reads,
	// checks and writes these groups only, and nothing when nothing changed. No groups stand for the whole set, as in
	// Read: only that change, or a Write, makes a set known whose default is unknown. The counts hold for any number of
	// writers, and fn may run again for them; two that change the same group hold a lock around it.
	Change(name string, groups []string, fn func(now []msg.Message) ([]msg.Message, error)) error
	// Read gives the value of name: the last write, or the default, not provided, while no writer answers. With
	// groups, it gives only the members of these groups of a set.
	Read(name string, groups ...string) (Value, error)
	// Count gives the counts of a set in groups, and no member.
	Count(name string) (Value, error)
	// Watch calls fn with the writes of name after the call, in order, until stop. Writes close together may reach
	// fn as one, the last; the last write always reaches it (HUB1.13). A set in groups gives its counts, no
	// member: a watcher that needs members reads the groups it needs.
	Watch(name string, fn func(Value)) (stop func(), err error)
	// Call asks the one responder of name and gives its answer, or its refusal. An answer is one message or a list
	// (log/read gives log lines); one message comes as a list of one.
	Call(name string, ask msg.Message) ([]msg.Message, error)
	// Answer makes fn the responder of name. One message goes as one; none or more go as a list. A *msg.Refusal of
	// fn reaches the caller as it is.
	Answer(name string, fn func(ask msg.Message) ([]msg.Message, error)) (stop func(), err error)
}

// Value is the value of a standard name as a reader sees it.
type Value struct {
	Name string
	// Messages hold the value: one message, or the members of a set or list. None for an empty value.
	Messages []msg.Message
	// Counts are the numbers of members of a set in groups (Count, Watch), by the field its contract counts.
	Counts map[string]int
	// Provided is false while no writer answers: Messages then hold the default of contracts.cue. It is false too for
	// a set that a writer gave some groups of and never the whole: Messages and Counts then hold these groups.
	Provided bool
	// Unknown marks the default that no writer can know yet: a reader shows "?", never "none". It is true too for
	// a set of which a writer gave some groups only: the rest is unknown.
	Unknown bool
	// Missing names the members of a family that have a writer and no whole value yet.
	Missing []string
	// Fixture names the recorded fixture of a default (contracts.cue `default.fixture`). Messages hold it when the
	// hub could load it.
	Fixture string
}
