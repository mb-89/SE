package io

import (
	"strings"
	"time"
)

// Trailer is one "Key: value" line at the end of a commit message (C37).
type Trailer struct{ Key, Value string }

// Trailers are the trailers of a commit in their order; a key may repeat (C37).
type Trailers []Trailer

// Get gives the value of the first trailer with the key, or "".
func (ts Trailers) Get(key string) string {
	for _, t := range ts {
		if t.Key == key {
			return t.Value
		}
	}
	return ""
}

// Commit is one commit as Git (C37) reports it. Message is the whole message, trailers included. Author is
// "name <email>".
type Commit struct {
	ID       string
	Date     time.Time
	Author   string
	Message  string
	Trailers Trailers
	Files    []string
	Texts    map[string]Text // of LogSince: what the commit did to the text of each file
	Cut      bool            // of LogSince: a shallow clone cuts the history here, so what came before is not known
}

// Text names the text that a file had before a commit and has after it, by an ID that two equal texts share; "" is no file.
type Text struct{ Was, Is string }

// Remote is a remote of the repository and its URL (DEC-U11: Installation finds components on them).
type Remote struct{ Name, URL string }

// Tag is a tag and the commit it names (C37).
type Tag struct{ Name, ID string }

// NoIdentity says whether the text of Git says that it knows no author or committer.
func NoIdentity(text string) bool {
	return strings.Contains(text, "identity unknown") || strings.Contains(text, "auto-detect email") || strings.Contains(text, "empty ident")
}

// Identity is the identity Git commits with (CR-13 #846). Only Installation uses it (VC1 D4).
type Identity interface {
	// Identity gives the name and email Git commits with (its settings, or its variables); "" for both when Git has
	// none and a commit would fail.
	Identity() (name, email string, err error)
	// SetIdentity saves name and email in Git's global settings (git config --global user.name, user.email).
	SetIdentity(name, email string) error
}

// Sent is a commit of a push with the lines that it adds. Its Files are not read.
type Sent struct {
	Commit
	Adds []Added
}

// Added are lines that stand together in the file at the path, the first at Line.
type Added struct {
	Path string
	Line int
	Text string
}

// Clone is what the components of a project need of the machine: the files of the clone, and what they ask of its Git; nil where the caller
// has no Git.
type Clone struct {
	Files Files
	Git   interface {
		Remotes() ([]Remote, error)
		RemoteTags(url string) ([]Tag, error)
		ShowRemote(url, tag, path string) ([]byte, error)
		Tracked(path string) (bool, error)
	}
}
