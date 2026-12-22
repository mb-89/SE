package io

import "errors"

// NotChecked is the one answer of a step whose input is not there (a file, or a value with no writer): the step did not
// do its work. It is no empty result: a gate refuses on it, a count shows "?", and a check reports it once.
type NotChecked struct {
	Input  string // the file or the value that the step reads
	Err    error  // why it cannot be read; nil, or ErrNotFound: it is missing
	Remedy string // what makes the input
}

// NotCheckedRule is the rule of the finding that marks a set of findings as a part: some files were checked, the tree was
// not. While it is in the set, a count that is 0 is "?".
const NotCheckedRule = "not-checked"

func (n NotChecked) Error() string {
	if n.Missing() {
		return "not checked: " + n.Input + " is missing"
	}
	return "not checked: " + n.Input + " cannot be read (" + n.Err.Error() + ")"
}

// Unwrap gives the reason; a missing input is ErrNotFound for errors.Is, whether a file or a value.
func (n NotChecked) Unwrap() error {
	if n.Err == nil {
		return ErrNotFound
	}
	return n.Err
}

// Missing says whether the input is not there; false: it is there, and it cannot be read.
func (n NotChecked) Missing() bool { return n.Err == nil || errors.Is(n.Err, ErrNotFound) }

// Need gives nil when a writer gave the value v, else the NotChecked of its reader.
func (v Value) Need(remedy string) error {
	if v.Provided {
		return nil
	}
	return NotChecked{Input: v.Name, Remedy: remedy}
}
