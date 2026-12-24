package land

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/settings/settingsfile"
)

// An agent may say yes to a release. What it could change for that without a word to the person stops it here.

// strict says whether the setting key says what a release checks, and where.
func strict(key string) bool {
	return strings.HasPrefix(key, "rule.") || key == "tests.command" || key == CopyKey
}

// seen refuses the yes of an agent to the commit tip when the project changed a setting of the checks since the release last, "" for none: the
// report names it, and no person reads the report before the tag. What stood at the last release went out then.
func seen(x sio.IO, last, tip string) *cli.Answer {
	at := func(rev string) (map[string]settingsfile.Entry, error) {
		if rev == "" {
			return nil, nil
		}
		b, err := x.VCS.Show(rev, sio.ProjectFile)
		if errors.Is(err, sio.ErrNotFound) {
			return nil, nil
		}
		es, _ := settingsfile.Parse(sio.ProjectFile, b)
		return es, err
	}
	was, err := at(last)
	now, no := at(tip)
	if err = errors.Join(err, no); err != nil {
		a := cli.Fail(errid.VcGit, "cannot read the settings of the last release ("+gitwords.Line(err)+")", "se release again")
		return &a
	}
	var changed []string
	for _, key := range slices.Sorted(maps.Keys(now)) {
		before, set := was[key]
		if value := fmt.Sprint(now[key].Value); strict(key) && (!set || fmt.Sprint(before.Value) != value) {
			changed = append(changed, key+" = "+value)
		}
	}
	if len(changed) == 0 {
		return nil
	}
	since := "no release before had it"
	if last != "" {
		since = "it is new since " + last
	}
	a := cli.Refuse(errid.LandReleaseFailed, "no tag: an agent says yes, and the project changed what a release checks: "+strings.Join(changed, ", ")+"; "+since,
		"the person looks at it and runs se release; or take the change back, then se release")
	return &a
}
