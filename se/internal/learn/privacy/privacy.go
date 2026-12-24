// Package privacy takes the private data out of a text of a project, with the list that the person set. Learn, the push and the sentinel use it.
package privacy

import (
	"regexp"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/learn/oplog"
	"se/internal/private"
)

// PrivateList gives the list of the private check: the public list, with the person's own at the path of the setting.
func PrivateList(x sio.IO) (*private.List, error) {
	where, _ := oplog.Setting(x, private.KeyList)
	list, _ := where.(string)
	return private.LoadFrom(x, private.Config{List: list})
}

// Cleaner gives the function that takes the private data out of a text: the home folder, and all that the private
// check finds. A text that is cut later goes through it before the cut, as no list knows half a token.
func Cleaner(x sio.IO) (func(string) string, error) {
	list, err := PrivateList(x)
	if err != nil {
		return nil, err
	}
	home := func(text string) string { return text }
	if len(x.Home) > 1 { // obs refuses a page that names it; a project folder of a harness names it with hyphens
		h := regexp.MustCompile(`(?:` + regexp.QuoteMeta(x.Home) + `|(/)` + regexp.QuoteMeta(harness.ProjectFolder(x.Home)) + `)\b`)
		home = func(text string) string { return h.ReplaceAllString(text, "$1~") }
	}
	return func(text string) string {
		out, _, _ := list.Check(private.KindFinding, home(text)) // it knows this kind; with an error no text would leave
		return out
	}, nil
}
