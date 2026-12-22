package forms

import (
	"html"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"testing"

	"se/internal/sedoc"
	"se/process/pages/form"
)

// code finds what only the makers of a template read: CUE, and the number of a decision or a requirement in brackets.
var code = regexp.MustCompile(`=~|!=|\s& |_\|_|\[\.\.\.|\bDEC-|\([A-Z]+\d+(\.\w+)?[),]|\bstring\b|\bint\b|\bSET\d|>=\d|\\\\[SdwbsW]`)

var markup = regexp.MustCompile(`(?s)<style.*?</style>|<script.*?</script>|<[^>]*>`)

// PG2.3 (IF4.c): a person never reads CUE or the number of a decision, in no form and in no message,
// whatever is wrong with the answers.
func TestAPersonReadsWords(t *testing.T) {
	in, err := Shipped(nil)
	if err != nil {
		t.Fatal(err)
	}
	ts, err := form.Templates(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, tp := range ts {
		t.Run(tp.Slug, func(t *testing.T) {
			t.Parallel() // each template has a CUE context of its own
			said := map[string]bool{}
			say := func(what, s string) {
				if hit := code.FindString(s); hit != "" && !said[s] {
					said[s] = true
					t.Errorf("%s, %s: %q in %s", tp.Slug, what, hit, s)
				}
			}
			page := func(what string, doc map[string]any, ps []bad) {
				d := form.Drawing{Template: tp, Served: true, Answers: doc}
				for _, p := range ps {
					d.Problems = append(d.Problems, p.Problem)
					say(what, p.Text)
					if want := regexp.MustCompile(`^(There is no such|These answers|This (answer is missing: |does not hold yet: ).+\.$|(?s:.+) is not allowed here\. Allowed: .+\.$)`); !want.MatchString(p.Text) {
						t.Errorf("%s, %s: %s says %q", tp.Slug, what, p.Pointer, p.Text)
					}
				}
				b, err := form.Draw(d, in.Tokens)
				if err != nil {
					t.Fatal(err)
				}
				for _, x := range markup.Split(string(b), -1) {
					if len(x) > 1 {
						say(what, html.UnescapeString(x))
					}
				}
			}
			page("empty", map[string]any{}, problems(tp, map[string]any{}))
			if len(tp.Valid) == 0 {
				return // the base of the items
			}
			doc := tp.Valid[slices.Sorted(maps.Keys(tp.Valid))[0]].(map[string]any)
			page("its example", doc, problems(tp, doc))
			var wrong func(at string, v any)
			wrong = func(at string, v any) {
				other := any("?!")
				if _, isList := v.([]any); isList {
					other = []any{}
				}
				for _, x := range []any{other, nil} {
					broken, err := sedoc.Apply(doc, []sedoc.Op{{Op: "replace", Path: at, Value: x}}, "")
					if x == nil {
						broken, err = sedoc.Apply(doc, []sedoc.Op{{Op: "remove", Path: at}}, "")
					}
					if err != nil {
						t.Fatal(err)
					}
					for _, p := range problems(tp, broken.(map[string]any)) {
						say(at, p.Text)
					}
				}
				switch y := v.(type) {
				case map[string]any:
					for _, k := range slices.Sorted(maps.Keys(y)) {
						wrong(at+"/"+k, y[k])
					}
				case []any:
					if len(y) > 0 {
						wrong(at+"/"+strconv.Itoa(0), y[0])
					}
				}
			}
			for _, k := range slices.Sorted(maps.Keys(doc)) {
				wrong("/"+k, doc[k])
			}
		})
	}
}
