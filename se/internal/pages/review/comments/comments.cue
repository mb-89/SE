// SE's forms of obs's comment format and SE's rules across entries (PG3.2 C3). obs's own definitions (#comment,
// #decision, #state, #names, #resolved and the overlay at the root) come from obs.schema.json, read by CUE's JSON
// Schema import; this file only adds to them. Each rule is a hidden field whose name says which rule failed: Go
// turns the name into the refusal's text.
import (
	"encoding/json"
	"list"
)

// #Island is the comment island of a saved copy: every author's entries, names the reader's (obs's #resolved).
#Island: #resolved & #Set

// #Returned is one reader's set, as obs-html extracts or posts it: names is required, and every entry is by one of
// names.
#Returned: #resolved & {names!: _} & #Authored & #Set

// #Authored: every comment and state is by one of names, every decision by a reviewer of names.
#Authored: {
	names:     [...string]
	comments:  [...]
	decisions: [...]
	states?:   [...]
	_inNames: {
		for i, c in comments {"comments[\(i)]": list.Contains(names, c.author) & true}
		for i, d in decisions {"decisions[\(i)]": list.Contains(names, d.reviewer) & true}
		if states != _|_ for i, s in states {"states[\(i)]": list.Contains(names, s.author) & true}
	}
	...
}

// #Set: the rules across the entries of one set, or of several sets together (CheckSets).
#Set: {
	comments:  [...]
	decisions: [...]
	states?:   [...]
	_states:   [...]
	if states != _|_ {
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		_states: states...
	}
	if states == _|_ {_states: []}

	// An id is used once across comments, decisions and states: a second use conflicts on its key.
	_unique: {
		for i, c in comments {(c.id): "comments[\(i)]"}
		for i, d in decisions {(d.id): "decisions[\(i)]"}
		for i, s in _states {(s.id): "states[\(i)]"}
	}
	_comments: {for c in comments {(c.id): true}}
	// A reply answers a comment of the set.
	_answers: {for c in comments if c.inReplyTo != _|_ {
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		(c.id): (_comments[c.inReplyTo] & true)...
	}}
	// A state entry names a comment of the set.
	_stateOf: {for s in _states {
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		(s.id): (_comments[s.target] & true)...
	}}
	// A reviewer decides a target once: a second decision conflicts on the key of reviewer and target.
	_decided: {
		for d in decisions {
			let t = [for k in ["abstract", "chapter", "node", "field", "quote", "prefix", "suffix", "start", "end"]
			if d.target[k] != _|_ {[k, d.target[k]]}]

			// NOTE(cue-fix): the spread operator below may not be needed: it only matters
			// if the value is a closed struct, or closes a nested struct at a path which
			// the enclosing struct also declares.
			("\(d.reviewer) \(json.Marshal(t))"): d.id...
		}
	}
	...
}
