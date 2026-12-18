package filter_test

import (
	"errors"
	"strings"
	"testing"

	"se/internal/items/filter"
)

// mustShort reads a short-form text and prints it as Bases.
func mustShort(t *testing.T, text string) string {
	t.Helper()
	n, err := filter.Shorthand(text)
	if err != nil {
		t.Fatalf("%q reads as a short form, and fails: %v", text, err)
	}
	return filter.String(n)
}

// P-1: each short form prints the expected Bases statement.
func TestEachShortFormTranslates(t *testing.T) {
	t.Parallel()
	cases := []struct{ short, bases string }{
		{``, `true`},
		{`Bands`, `se.text.contains("bands")`},
		{`"two Words"`, `se.text.contains("two words")`},
		{`status: Done`, `file.hasProperty("status") && status.toString().lower().contains("done")`},
		{`status:done`, `file.hasProperty("status") && status.toString().lower().contains("done")`},
		{`a and b`, `se.text.contains("a") && se.text.contains("b")`},
		{`a AND b`, `se.text.contains("a") && se.text.contains("b")`},
		{`a b`, `se.text.contains("a") && se.text.contains("b")`},
		{`a or b`, `se.text.contains("a") || se.text.contains("b")`},
		{`not a`, `!se.text.contains("a")`},
		{`-a`, `!se.text.contains("a")`},
		{`-kind: tool`, `!(file.hasProperty("kind") && kind.toString().lower().contains("tool"))`},
		{`(a or b) c`, `(se.text.contains("a") || se.text.contains("b")) && se.text.contains("c")`},
		{`doors*`, `/doors.*/i.matches(se.text)`},
		{`a.b*`, `/a\.b.*/i.matches(se.text)`},
		{`/say\s+so/`, `/say\s+so/i.matches(se.text)`},
		{`/a\/b/`, `/a\/b/i.matches(se.text)`},
		{`name: /^the tree$/`, `file.hasProperty("name") && /^the tree$/i.matches(name.toString())`},
		{`detail: doors*`, `file.hasProperty("detail") && /doors.*/i.matches(detail.toString())`},
		{`said: "breaks a rule"`, `file.hasProperty("said") && said.toString().lower().contains("breaks a rule")`},
		{`depends-on: x`, `file.hasProperty("depends-on") && note["depends-on"].toString().lower().contains("x")`},
		{`file: x`, `file.hasProperty("file") && note["file"].toString().lower().contains("x")`},
		{`file.folder: Docs`, `file.folder.toString().lower().contains("docs")`},
		{`se.downstream: CR-4`, `se.downstream.toString().lower().contains("cr-4")`},
		{`say: "a \"b\""`, `file.hasProperty("say") && say.toString().lower().contains("a \"b\"")`},
	}
	for _, c := range cases {
		if got := mustShort(t, c.short); got != c.bases {
			t.Errorf("%q prints\n  %s\nand printed\n  %s", c.short, c.bases, got)
		}
	}
}

// P-2: a bad filter names the place of the error, and gives a remedy.
func TestBadFilterNamesThePlace(t *testing.T) {
	t.Parallel()
	cases := []struct {
		read   func(string) (*filter.Node, error)
		text   string
		column int
		cause  string
	}{
		{filter.Shorthand, `(a or b`, 1, "bracket"},
		{filter.Shorthand, `a b)`, 4, "bracket"},
		{filter.Shorthand, `a and`, 3, "nothing after"},
		{filter.Shorthand, `x or (a and)`, 9, "nothing after"},
		{filter.Shorthand, `not`, 1, "nothing after"},
		{filter.Shorthand, `a (`, 3, "nothing after"},
		{filter.Shorthand, `kind:`, 1, "no value"},
		{filter.Shorthand, `x kind: )`, 3, "no value"},
		{filter.Shorthand, `ab /[a/`, 4, "regular expression"},
		{filter.Shorthand, `ab /open`, 4, "not closed"},
		{filter.Shorthand, `ab "open`, 4, "not closed"},
		{filter.Parse, `(a || b`, 1, "bracket"},
		{filter.Parse, `a || b)`, 7, "bracket"},
		{filter.Parse, `a &&`, 3, "nothing after"},
		{filter.Parse, `a == "x`, 6, "not closed"},
		{filter.Parse, `/(?<=a)b/.matches(x)`, 1, "regular expression"},
		{filter.Parse, `/ab`, 1, "not closed"},
		{filter.Parse, `a = 1`, 3, "=="},
		{filter.Parse, `a b`, 3, "end"},
		{filter.Parse, `f(a`, 2, "bracket"},
		{filter.Parse, `x[1`, 2, "bracket"},
		{filter.Parse, `/a/q.matches(x)`, 1, "flag"},
		{filter.Parse, `a # b`, 3, "character"},
	}
	for _, c := range cases {
		_, err := c.read(c.text)
		var fe *filter.Error
		if !errors.As(err, &fe) {
			t.Errorf("%q is refused with a *filter.Error, and gave %v", c.text, err)
			continue
		}
		if fe.Column != c.column || !strings.Contains(fe.Cause, c.cause) {
			t.Errorf("%q fails at column %d with %q, and gave column %d: %v", c.text, c.column, c.cause, fe.Column, fe)
		}
		if fe.Remedy == "" || fe.Expectation == "" {
			t.Errorf("%q gives an expectation and a remedy, and gave %#v", c.text, fe)
		}
		if !strings.HasPrefix(fe.Error(), "column ") {
			t.Errorf("%q names its column first, and reads %q", c.text, fe.Error())
		}
	}
}

// P-3: or binds weaker than and, and not binds strongest.
func TestPrecedence(t *testing.T) {
	t.Parallel()
	if got := mustShort(t, `a or b c`); got != `se.text.contains("a") || se.text.contains("b") && se.text.contains("c")` {
		t.Errorf("a or b c is a or (b and c), and printed %s", got)
	}
	if got := mustShort(t, `(a or b) and not (c or d)`); got !=
		`(se.text.contains("a") || se.text.contains("b")) && !(se.text.contains("c") || se.text.contains("d"))` {
		t.Errorf("brackets hold, and printed %s", got)
	}
	if got := mustShort(t, `not a b`); got != `!se.text.contains("a") && se.text.contains("b")` {
		t.Errorf("not a b is (not a) and b, and printed %s", got)
	}
	n, err := filter.Parse(`1 + 2 * 3 == 7 || !x && y`)
	if err != nil {
		t.Fatal(err)
	}
	is := func(n *filter.Node, kind, op string) bool { return n != nil && n.Kind == kind && n.Text == op }
	or := n
	if !is(or, "binary", "||") {
		t.Fatalf("|| is the root, and the root is %#v", n)
	}
	eq := or.Kids[0]
	if !is(eq, "binary", "==") {
		t.Fatalf("== is under ||, and found %#v", eq)
	}
	if plus := eq.Kids[0]; !is(plus, "binary", "+") {
		t.Fatalf("+ is under ==, and found %#v", plus)
	} else if times := plus.Kids[1]; !is(times, "binary", "*") {
		t.Fatalf("* is under +, and found %#v", times)
	}
	if and := or.Kids[1]; !is(and, "binary", "&&") {
		t.Fatalf("&& is under ||, and found %#v", and)
	} else if not := and.Kids[0]; !is(not, "unary", "!") {
		t.Fatalf("! binds to x only, and found %#v", not)
	}
	for text, want := range map[string]string{
		`(a || b) && c`:      `(a || b) && c`,
		`a - (b - c)`:        `a - (b - c)`,
		`(a - b) - c`:        `a - b - c`,
		`!(a == b)`:          `!(a == b)`,
		`-(1 + 2)`:           `-(1 + 2)`,
		`(a).b`:              `a.b`,
		`(a + b).toString()`: `(a + b).toString()`,
	} {
		n, err := filter.Parse(text)
		if err != nil {
			t.Errorf("%q fails: %v", text, err)
			continue
		}
		if got := filter.String(n); got != want {
			t.Errorf("%q prints %q, and printed %q", text, want, got)
		}
	}
}

// basesForms are the statements of the official Bases syntax and functions pages, in SE's print form.
var basesForms = []string{
	`file.hasTag("tag")`,
	`file.hasTag("book") && file.hasLink("Textbook")`,
	`file.inFolder("Required Reading")`,
	`status != "done"`,
	`formula.ppu > 5`,
	`price > 2.1`,
	`if(price, price.toFixed(2) + " dollars")`,
	`(price / age).toFixed(2)`,
	`file.ext == "md"`,
	`file.mtime > now() - "1 week"`,
	`date("2024-12-01") + "1M" + "4h" + "3m"`,
	`note.release_date - today()`,
	`note["price"] > 3`,
	`file.hasLink(this.file)`,
	`author == this`,
	`authors.contains(this)`,
	`property[0] == "x"`,
	`[1, 2, 3].containsAll(2, 3)`,
	`"a:b:c:d".replace(/:/g, "-") == "a-b-c-d"`,
	`/abc/.matches("abcde")`,
	`radius * (2 * 3.14) >= 10 % 3`,
	`list(tags).filter(value.startsWith("x")).length > 0`,
	`link(file.ctime.date().toString(), "display")`,
	`file.properties.isEmpty() || !file.hasProperty("x")`,
	`true && false`,
	`-price < 0`,
	`file.name.lower().contains("ü")`,
}

// P-4: each form of the official Bases pages parses, and prints back the same.
func TestBasesFormsParse(t *testing.T) {
	t.Parallel()
	for _, text := range basesForms {
		n, err := filter.Parse(text)
		if err != nil {
			t.Errorf("%q parses, and fails: %v", text, err)
			continue
		}
		if got := filter.String(n); got != text {
			t.Errorf("%q prints back the same, and printed %q", text, got)
		}
	}
	n, err := filter.Parse(`  'single' == x  `)
	if err != nil || filter.String(n) != `"single" == x` {
		t.Errorf("single quotes print as double quotes, and gave %v %v", n, err)
	}
	if n, err := filter.Parse(""); err != nil || filter.String(n) != "true" {
		t.Errorf("the empty statement is true, and gave %v %v", n, err)
	}
}

// P-5: quackitect's filter cases translate, and its half-typed cases fail with a place.
func TestQuackitectCasesTranslate(t *testing.T) {
	t.Parallel()
	for _, text := range []string{
		"read", "tool: read", "level: warn", "kind: prompt or vale", "not kind: tool", "-kind:tool",
		`said: "breaks a rule"`, "detail: doors*", `text: /say\s+so/`, "details: say", "nosuchfield: x",
		"(tool or vale) warn", "state: closed", "three bands", "name: /^the window$/", "urgent: true",
		"not urgent: true",
	} {
		out := mustShort(t, text)
		if _, err := filter.Parse(out); err != nil {
			t.Errorf("%q translates to Bases that parses again, and %q fails: %v", text, out, err)
		}
	}
	for _, text := range []string{`"open`, "/open", "(a or", "kind:", "a and", "/[a/"} {
		_, err := filter.Shorthand(text)
		var fe *filter.Error
		if !errors.As(err, &fe) || fe.Column < 1 {
			t.Errorf("%q fails with a place, and gave %v", text, err)
		}
	}
}

// P-6: a .base filters value reads into the same tree, and an error names its YAML line.
func TestYAMLFilters(t *testing.T) {
	t.Parallel()
	src := `or:
  - file.hasTag("tag")
  - and:
      - file.hasTag("book")
      - file.hasLink("Textbook")
  - not:
      - file.hasTag("book")
      - file.inFolder("Required Reading")
`
	n, err := filter.ParseYAML([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	want := `file.hasTag("tag") || file.hasTag("book") && file.hasLink("Textbook") || ` +
		`!(file.hasTag("book") || file.inFolder("Required Reading"))`
	if got := filter.String(n); got != want {
		t.Errorf("the syntax page's filter prints\n  %s\nand printed\n  %s", want, got)
	}
	n, err = filter.ParseYAML([]byte(`'status != "done"'`))
	if err != nil || filter.String(n) != `status != "done"` {
		t.Errorf("a single statement reads, and gave %v %v", n, err)
	}
	for src, want := range map[string]string{"and: []": "true", "": "true"} {
		if n, err := filter.ParseYAML([]byte(src)); err != nil || filter.String(n) != want {
			t.Errorf("%q is %s, and gave %v %v", src, want, n, err)
		}
	}
	bad := "and:\n  - a == 1\n  - 'b == (2'\n"
	_, err = filter.ParseYAML([]byte(bad))
	var fe *filter.Error
	if !errors.As(err, &fe) || fe.Line != 3 || fe.Column != 11 {
		t.Errorf("the bad statement names line 3, column 11, and gave %#v", err)
	} else if !strings.HasPrefix(fe.Error(), "line 3, column 11: ") {
		t.Errorf("the error names its line, and reads %q", fe.Error())
	}
	_, err = filter.ParseYAML([]byte("any:\n  - a\n"))
	if !errors.As(err, &fe) || fe.Line != 1 || !strings.Contains(fe.Cause, "any") {
		t.Errorf("an unknown key is refused at line 1, and gave %#v", err)
	}
}

// P-7: a function that the official Bases pages do not list is refused at its place.
func TestUnknownFunctionRefused(t *testing.T) {
	t.Parallel()
	for text, column := range map[string]int{
		`file.hasTagz("x")`:     6,
		`a && foo()`:            6,
		`x.lower().shout()`:     11,
		`a.b.c.d()`:             7,
		`file.hasTag("x").y(1)`: 18,
	} {
		_, err := filter.Parse(text)
		var fe *filter.Error
		if !errors.As(err, &fe) || fe.Column != column {
			t.Errorf("%q is refused at column %d, and gave %v", text, column, err)
		}
	}
}

// P-8: the box reads Bases when the text has a Bases operator or call, and the short form else.
func TestBoxChoosesTheForm(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		`status: done`:              `file.hasProperty("status") && status.toString().lower().contains("done")`,
		`a -b`:                      `se.text.contains("a") && !se.text.contains("b")`,
		`"a == b"`:                  `se.text.contains("a == b")`,
		`/a|b/`:                     `/a|b/i.matches(se.text)`,
		`x == 1`:                    `x == 1`,
		`priority >= 2`:             `priority >= 2`,
		`!done`:                     `!done`,
		`file.hasTag("x")`:          `file.hasTag("x")`,
		`a && b`:                    `a && b`,
		`(a || b)`:                  `a || b`,
		`(tool or vale) warn`:       `(se.text.contains("tool") || se.text.contains("vale")) && se.text.contains("warn")`,
		`file.mtime < now() - "1d"`: `file.mtime < now() - "1d"`,
	} {
		n, err := filter.Box(text)
		if err != nil {
			t.Errorf("%q reads, and fails: %v", text, err)
			continue
		}
		if got := filter.String(n); got != want {
			t.Errorf("the box reads %q as %s, and gave %s", text, want, got)
		}
	}
}

// P-9: a printed tree parses back to the same print.
func TestRoundTrip(t *testing.T) {
	t.Parallel()
	texts := append([]string{}, basesForms...)
	for _, short := range []string{"a or b c", "-kind: tool", "depends-on: /x(y)?/", `x: "a/b"`, "a/b*"} {
		texts = append(texts, mustShort(t, short))
	}
	for _, text := range texts {
		n, err := filter.Parse(text)
		if err != nil {
			t.Errorf("%q parses, and fails: %v", text, err)
			continue
		}
		again, err := filter.Parse(filter.String(n))
		if err != nil || filter.String(again) != filter.String(n) {
			t.Errorf("%q prints back the same, and gave %v %v", text, again, err)
		}
	}
}

// P-10: no text makes a reader panic, and each tree that reads prints a statement that reads to the same print.
func FuzzReaders(f *testing.F) {
	for _, s := range append([]string{"a or b c", `x: "a/b"`, "/[a/", "(a", `f(`, "a.b[", "-", "!"}, basesForms...) {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		for _, read := range []func(string) (*filter.Node, error){filter.Parse, filter.Shorthand, filter.Box} {
			n, err := read(text)
			if err != nil {
				continue
			}
			printed := filter.String(n)
			again, err := filter.Parse(printed)
			if err != nil {
				t.Fatalf("%q prints %q, which fails: %v", text, printed, err)
			}
			if filter.String(again) != printed {
				t.Fatalf("%q prints %q, and then %q", text, printed, filter.String(again))
			}
		}
	})
}
