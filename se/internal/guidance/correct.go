package guidance

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/state"
)

const (
	correctionsPath   = ".se/corrections.toml"
	correctionsFormat = "corrections/1"
)

// correction is one kept correction (C08): its id, the person's words and the check it became ("" for none yet).
type correction struct{ id, words, check string }

// Correct is `se correct "<words>"` (C08): it keeps the person's correction in .se/corrections.toml. The same
// correction a second time is the DEC4 tripwire: it is not kept again, and the answer says so. Only in an SE
// project (C13). The check a correction becomes is derived from the words (a model's work): SE proposes none.
func Correct(x sio.IO, args []string) cli.Answer {
	words := strings.Join(strings.Fields(strings.Join(args, " ")), " ")
	switch {
	case state.Mode(x.Files) != "SE":
		return cli.Refuse("foreign project: SE keeps no corrections here", "se new <name> starts an SE project")
	case words == "":
		return cli.Refuse("a correction needs the person's words", `se correct "<words>"`)
	}
	var a cli.Answer
	err := x.Files.Update(correctionsPath, owner, func(old []byte) ([]byte, error) {
		kept, err := corrections(old)
		if err != nil {
			return nil, err
		}
		top := 0
		for _, c := range kept {
			if same(c.words, words) {
				a = cli.Result(c.id + " already kept; " + checkOf(c)).Log("repeated=" + c.id)
				return nil, nil
			}
			n, _ := strconv.Atoi(strings.TrimPrefix(c.id, "c-"))
			top = max(top, n)
		}
		id := fmt.Sprintf("c-%03d", top+1)
		a = cli.Result("kept as " + id + "; proposed check: none (derive one from the words)")
		if old == nil {
			old = []byte("format = " + strconv.Quote(correctionsFormat) + "\n")
		}
		return fmt.Appendf(old, "\n[[correction]]\nid = %q\nwords = %q\n", id, words), nil
	})
	var nw api.Newer
	if errors.As(err, &nw) {
		return cli.Refuse(nw.Refusal())
	}
	if err != nil {
		return cli.Fail("cannot keep the correction ("+err.Error()+")", "check "+correctionsPath+" and run se correct again")
	}
	return a
}

// checkOf says what became of the check of a kept correction.
func checkOf(c correction) string {
	if c.check == "" {
		return "it has no check yet"
	}
	return "its check is " + c.check
}

// same says whether two corrections have the same words: letter case, blanks and the stop at the end do not count.
func same(a, b string) bool {
	norm := func(s string) string { return strings.Join(strings.Fields(strings.TrimRight(s, ".! ")), " ") }
	return strings.EqualFold(norm(a), norm(b))
}

// corrections reads .se/corrections.toml (corrections/1): a format line, then one [[correction]] table each, with
// one `key = "value"` line per field. Other keys are kept in the file and not read here.
func corrections(b []byte) ([]correction, error) {
	var out []correction
	format := ""
	for i, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if l == "[[correction]]" {
			out = append(out, correction{})
			continue
		}
		k, v, _ := strings.Cut(l, "=")
		k = strings.TrimSpace(k)
		var field *string
		switch {
		case len(out) == 0 && k == "format":
			field = &format
		case len(out) == 0:
		case k == "id":
			field = &out[len(out)-1].id
		case k == "words":
			field = &out[len(out)-1].words
		case k == "check":
			field = &out[len(out)-1].check
		}
		if field == nil {
			continue
		}
		v, err := strconv.Unquote(strings.TrimSpace(v))
		if err != nil {
			return nil, fmt.Errorf("%s line %d: cannot read %q", correctionsPath, i+1, l)
		}
		*field = v
	}
	switch {
	case b == nil:
		return nil, nil
	case format == "":
		return nil, fmt.Errorf("%s has no format line; %s required", correctionsPath, correctionsFormat)
	}
	return out, api.CheckFormat(format, correctionsFormat)
}
