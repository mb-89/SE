package msg

import (
	"errors"
	"strings"
)

// The one line in which SE shows an error (C43, Q5). Each program of SE writes it, also the hub, which knows no module.

// Line gives a refusal as one line; its ID, where it has one, comes first (DEC-U81).
func Line(id, cause, expectation, remedy string) string {
	return WithID(id, First(cause)) + "; expected: " + First(expectation) + "; remedy: " + First(remedy)
}

// WithID puts the ID of an error before its cause; "" is no ID.
func WithID(id, cause string) string {
	if id == "" {
		return cause
	}
	return id + ": " + cause
}

// CauseOf gives the cause of an error alone: the remedy of a refusal is for the caller of the part, not for the reader.
func CauseOf(err error) string {
	var r *Refusal
	if errors.As(err, &r) {
		return r.Cause
	}
	return err.Error()
}

// First gives the first line of s that is not blank. A parenthesis that the cut leaves open is closed, so the line
// reads whole: "cannot commit in p (Author identity unknown)" (CR-13 #845).
func First(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		l = strings.TrimRight(l, " \t\r")
		if l != strings.TrimSpace(s) {
			l += strings.Repeat(")", max(0, strings.Count(l, "(")-strings.Count(l, ")")))
		}
		return l
	}
	return ""
}
