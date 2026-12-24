package localdoor

import (
	"se/internal/io/localdoor/inprocess"
	"se/internal/io/localdoor/talk"
)

// The words of package talk that only the tests of the door use.

type InProcess = inprocess.Server

const Remedy = talk.Remedy

func StartAt(user string) int    { return talk.StartAt(user) }
func Unescape(s string) string   { return talk.Unescape(s) }
func PathOf(uri string) string   { return talk.PathOf(uri) }
func URIOf(top, p string) string { return talk.URIOf(top, p) }
