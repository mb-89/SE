// Guidance per step (PS1.2, F8.a, DEC-6b, DEC-6e): tags pick a use's notes, CUE orders them and checks the pins.
// Go fills `uses` (each use's tags), `notes` (keyed by the note's file below guidance/) and `pins`, and reads
// `resolved`, `orphans` and `names`.
package model

import (
	"crypto/sha256"
	"encoding/hex"
	"list"
	"path"
	"strings"
)

// #Word is a tag or a skill's name: lowercase words joined by "-".
#Word: =~"^[a-z0-9]+(-[a-z0-9]+)*$"

// #Note is one note: its front matter, its file and its text.
#Note: {
	// A skill's name is a word, as a harness names a skill; a rule's or tool's name may split words by blanks.
	name!:        string
	description!: string & !=""
	kind!:        "skill" | "rule" | "tool"
	tags:         [...#Word] | *[]
	file!:        string
	text:         string

	if kind == "skill" {name: #Word...}
	if kind != "skill" {name: =~"^[a-z0-9]+([ -][a-z0-9]+)*$"}

	// The tag set: each folder of the file and the front matter's tags.
	set: {
		for t in tags {(t): true}
		for f in strings.Split(path.Dir(file, path.Unix), "/") if f != "." {(f): true}
	}
	ntags: len([for t, _ in set {
		// TODO(cue-fix): under the old semantics the embedding below closed the
		// enclosing struct when the comprehension fired; it no longer does.
		t...
	}])
	digest: strings.SliceRunes(hex.Encode(sha256.Sum256('\(text)')), 0, 12)
}

uses: [string]: tags: [string]: true
notes: [string]~(F,_): #Note & {file: F}
pins: [string]: [string]: string
// Go sets pinned when a pins file exists: with none, nothing is pinned yet and nothing drifts.
pinned: bool | *false

// Two notes of one name conflict here.
names: {for f, n in notes {
	// NOTE(cue-fix): the spread operator below may not be needed: it only matters
	// if the value is a closed struct, or closes a nested struct at a path which
	// the enclosing struct also declares.
	(n.name): f...
}}

// A note reaches a use that has all of its tags; general before specific: fewer tags first, then by name. Uses with
// the same tags get the same notes, so the notes are picked once per tag set.
let N = notes
_key: {for id, u in uses {
	(id): strings.Join(list.SortStrings([for t, _ in u.tags {
		// TODO(cue-fix): under the old semantics the embedding below closed the
		// enclosing struct when the comprehension fired; it no longer does.
		t...
	}]), " ")
}}
_sets: {for id, u in uses {
	// NOTE(cue-fix): the spread operator below may not be needed: it only matters
	// if the value is a closed struct, or closes a nested struct at a path which
	// the enclosing struct also declares.
	(_key[id]): u.tags...
}}
_picks: {
	for k, ts in _sets {
		(k): list.Sort([for f, n in N if len([for t, _ in n.set if (*ts[t] | false) == false {
			// TODO(cue-fix): under the old semantics the embedding below closed the
			// enclosing struct when the comprehension fired; it no longer does.
			t...
		}]) == 0 {
			{file: f, name: n.name, ntags: n.ntags, digest: n.digest}
		}], {x: _, y: _, less: x.ntags < y.ntags || (x.ntags == y.ntags && x.name < y.name)})
	}
}
resolved: {
	for id, u in uses {
		(id): {
			// Each picked note by its file, name and digest; Go reads the notes themselves from `notes`.
			//
			// NOTE(cue-fix): the spread operator below may not be needed: it only matters
			// if the value is a closed struct, or closes a nested struct at a path which
			// the enclosing struct also declares.
			notes: _picks[_key[id]]...
			_have: {for n in notes {
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				(n.name): n.digest...
			}}
			// NOTE(cue-fix): the spread operator below may not be needed: it only matters
			// if the value is a closed struct, or closes a nested struct at a path which
			// the enclosing struct also declares.
			_pin: (*pins[id] | {})...
			_drift: {
				if pinned for n, d in _have if (*_pin[n] | "") != d {(n): true}
				if pinned for n, _ in _pin if (*_have[n] | "") == "" {(n): true}
			}
			drift: list.SortStrings([for n, _ in _drift {
				// TODO(cue-fix): under the old semantics the embedding below closed the
				// enclosing struct when the comprehension fired; it no longer does.
				n...
			}])
		}
	}
}

// The notes no use gets, by file.
_reached: {for _, r in resolved for n in r.notes {(n.file): true}}
orphans: list.SortStrings([for f, _ in notes if (*_reached[f] | false) == false {
	// TODO(cue-fix): under the old semantics the embedding below closed the
	// enclosing struct when the comprehension fired; it no longer does.
	f...
}])
