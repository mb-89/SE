package land

import (
	"cmp"
	"errors"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/process"
	"se/internal/state"
	"se/internal/vc/trail"
	wstate "se/internal/work/state"
)

// NoteLine is the trailer of a commit that changes something a person notices: its value is the line of the release notes
// (CK5.5). The merge commit of an issue has it, with the issue at the end, and se-flow writes it: "Release-Note: <one sentence> (<ID>)".
const NoteLine = "Release-Note"

// wants gives a line for each requirement of the small process that is new, changed or gone since the tag last; "" compares with
// nothing. Git has both texts. While a step is not done, nobody knows whether the project does what they say: then there are none,
// and the report names the steps (undone). The full process says what changed with NoteLine, for each issue.
func wants(x sio.IO, last string) ([]string, error) {
	if process.SizeOf(x.Files, x.VCS) != process.Small {
		return nil, nil
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	if left, err := undone(x); err != nil || len(left) > 0 {
		return nil, err
	}
	return asChanged(x.VCS, model, last)
}

// asChanged compares the requirements of HEAD with those of the tag last.
func asChanged(g sio.VersionControl, model []state.Step, last string) (out []string, err error) {
	for _, s := range model {
		for _, h := range s.Holds {
			if h.Items == nil || h.Items.Results {
				continue
			}
			at := func(ref string) (ids []string, texts map[string]string) {
				texts = map[string]string{}
				b, no := g.Show(ref, h.In)
				if no != nil && !errors.Is(no, sio.ErrNotFound) { // none there: every requirement is new
					err = cmp.Or(err, no)
				}
				for _, i := range wstate.ItemTexts(h, string(b)) {
					t := i.Text
					for _, l := range h.Items.Labels {
						t, _, _ = strings.Cut(t, l.Name+":")
					}
					ids, texts[i.ID] = append(ids, i.ID), strings.Join(strings.Fields(t), " ")
				}
				return ids, texts
			}
			now, says := at("HEAD")
			var before []string
			was := map[string]string{}
			if last != "" {
				before, was = at(last)
			}
			for _, id := range now {
				switch old, there := was[id]; {
				case !there:
					out = append(out, "New: "+says[id]+" ("+id+")")
				case old != says[id]:
					out = append(out, "Changed: "+says[id]+" ("+id+")")
				}
			}
			for _, id := range before {
				if _, there := says[id]; !there {
					out = append(out, "Gone: "+was[id]+" ("+id+")")
				}
			}
		}
	}
	return out, err
}

// undone gives the steps of the small process that are not done.
func undone(x sio.IO) ([]string, error) {
	if process.SizeOf(x.Files, x.VCS) != process.Small {
		return nil, nil
	}
	st, err := asDerived(x)
	return st.OutOfDate, err
}

// asDerived gives what the Work queue derives of each step. A release stops here too where Git cannot say what the remote's default branch
// has more: a release that leaves work out must know it.
func asDerived(x sio.IO) (wstate.States, error) {
	_, st, err := state.States(x, x.VCS)
	if err == nil && !wstate.HasFlow(x.Files) { // a card's branch joins the newest state when it is handed in
		_, err = trail.Behind(x.VCS)
	}
	return st, err
}

// notes gives the release notes: the lines of wants, then those of the commits since the last tag, which come newest first: one
// line for each NoteLine, the oldest first, then an empty line; "" for none. An issue has one line, its newest. A commit that git revert took back
// has none.
func notes(since []sio.Commit, wants []string) string {
	issue := regexp.MustCompile(` \(([^()\s]+)\)$`)
	reverts := regexp.MustCompile(`(?m)^This reverts commit ([0-9a-f]{40,64})\b`)
	out := ""
	gone, told := map[string]bool{}, map[string]bool{}
	for _, c := range since {
		if gone[c.ID] {
			continue
		}
		if m := reverts.FindStringSubmatch(c.Message); m != nil {
			gone[m[1]] = true
		}
		mine := ""
		for _, t := range c.Trailers {
			if t.Key != NoteLine || t.Value == "" {
				continue
			}
			of := t.Value
			if m := issue.FindStringSubmatch(t.Value); m != nil {
				of = m[1]
			}
			if !told[of] {
				told[of] = true
				mine += "- " + strings.TrimSpace(t.Value) + "\n"
			}
		}
		out = mine + out
	}
	for _, l := range slices.Backward(wants) {
		out = "- " + l + "\n" + out
	}
	if out != "" {
		out += "\n"
	}
	return out
}
