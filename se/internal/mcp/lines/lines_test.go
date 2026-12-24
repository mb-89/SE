package lines

import (
	"slices"
	"strings"
	"testing"
)

// A line that is longer than the most is handed on as too long, also where its start has blanks only: else its request gets no answer.
// Follow writes what it read to a server that reads it in the same way, so the second reading gives the same.
func TestALineOfBlanksThatIsTooLongIsHandedOn(t *testing.T) {
	const most = 8
	blanks := strings.Repeat(" ", 3*4096) // more than the reader holds at once, so the line is cut
	for name, c := range map[string]struct {
		line string
		want string // "": the line is longer than the most
	}{
		"blanks, and a request behind them": {line: blanks + `{"id":1}`},
		"one blank too many":                {line: strings.Repeat(" ", most) + "1"},
		"a request, and blanks behind it":   {line: `{"id":1}` + blanks},
		"as long as the most":               {line: `{"id":1}`, want: `{"id":1}`},
		"short, with blanks":                {line: "  12  \r", want: "12"},
	} {
		text := c.line + "\n \n\nnext"
		for _, reading := range []string{"the first", "the second"} {
			var got []string
			if err := Each(strings.NewReader(text), most, func(line []byte) error { got = append(got, string(line)); return nil }); err != nil {
				t.Fatal(err)
			}
			if len(got) != 2 || got[1] != "next" || c.want == "" && len(got[0]) <= most || c.want != "" && got[0] != c.want {
				t.Errorf("%s, %s reading: %d lines, of the lengths %v; want the line and the next one", name, reading, len(got), lengths(got))
			}
			text = strings.Join(got, "\n") + "\n"
		}
	}
	var got []string
	_ = Each(strings.NewReader(blanks+"1\n"+blanks+"\n"), 0, func(line []byte) error { got = append(got, string(line)); return nil })
	if !slices.Equal(got, []string{"1"}) {
		t.Errorf("with no most each line is whole: the lengths %v; want one line of one byte", lengths(got))
	}
}

// lengths gives the length of each line.
func lengths(lines []string) (out []int) {
	for _, l := range lines {
		out = append(out, len(l))
	}
	return out
}
