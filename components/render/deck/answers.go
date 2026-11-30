package deck

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"se/components/render/pyjson"
)

// changes are one line per kind of change the person made to decision figure name. The fields are
// obs's `figureChanges`; `vetoes`, `lifts` and `datum` as obs v3.2.0's answers.schema.json defines
// them (SE reads that schema nowhere as data). A field absent is unchanged.
func changes(name string, change pyjson.Object) []string {
	var lines []string
	if weights := object(change.Value("weights")); len(weights) > 0 {
		var parts []string
		for _, w := range weights {
			parts = append(parts, w.Key+" "+general(w.Value))
		}
		lines = append(lines, name+" weights: "+strings.Join(parts, ", "))
	}
	for _, letter := range sortedPairs(object(change.Value("marks"))) {
		marks := object(letter.Value)
		if len(marks) == 0 {
			continue
		}
		var parts []string
		for _, m := range marks {
			parts = append(parts, m.Key+" "+signed(m.Value))
		}
		lines = append(lines, fmt.Sprintf("%s marks of %s: %s", name, letter.Key, strings.Join(parts, ", ")))
	}
	if vetoes := list(change.Value("vetoes")); len(vetoes) > 0 {
		var names []string
		for _, v := range vetoes {
			names = append(names, str(v))
		}
		sort.Strings(names)
		lines = append(lines, name+" vetoes: "+strings.Join(names, ", "))
	}
	for _, letter := range sortedPairs(object(change.Value("lifts"))) {
		lifted := list(letter.Value)
		if len(lifted) == 0 {
			continue
		}
		var names []string
		for _, v := range lifted {
			names = append(names, str(v))
		}
		lines = append(lines, fmt.Sprintf("%s lifted vetoes of %s: %s", name, letter.Key, strings.Join(names, ", ")))
	}
	if datum := change.Value("datum"); truthy(datum) {
		lines = append(lines, name+" datum: "+str(datum))
	}
	for _, letter := range sortedPairs(object(change.Value("rulings"))) {
		ruling := object(letter.Value)
		tripwire := ""
		if truthy(ruling.Value("tripwire")) {
			tripwire = ", tripwire: " + str(ruling.Value("tripwire"))
		}
		said := "none"
		if v, ok := ruling.Get("ruling"); ok {
			said = str(v)
		}
		lines = append(lines, fmt.Sprintf("%s ruling on %s: %s%s", name, letter.Key, said, tripwire))
	}
	if winner := change.Value("winner"); truthy(winner) {
		lines = append(lines, name+" winner with these changes: "+str(winner))
	}
	return lines
}

func sortedPairs(o pyjson.Object) pyjson.Object {
	sorted := append(pyjson.Object{}, o...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Key < sorted[j].Key })
	return sorted
}

// general is a number as Python's `{value:g}` writes it.
func general(v any) string {
	f, err := strconv.ParseFloat(str(v), 64)
	if err != nil {
		return str(v)
	}
	text := strconv.FormatFloat(f, 'g', 6, 64)
	if mantissa, exponent, ok := strings.Cut(text, "e"); ok {
		sign, digits := exponent[:1], strings.TrimLeft(exponent[1:], "0")
		if len(digits) < 2 {
			digits = fmt.Sprintf("%02s", digits)
		}
		return mantissa + "e" + sign + digits
	}
	return text
}

// signed is an integer as Python's `{value:+d}` writes it.
func signed(v any) string {
	n, err := strconv.Atoi(str(v))
	if err != nil {
		return str(v)
	}
	return fmt.Sprintf("%+d", n)
}

// Summary is what the agent acts on, per decision; an error names what is malformed.
func Summary(payload any) (string, error) {
	verdicts, ok := object(payload).Get("verdicts")
	if _, isList := verdicts.([]any); !ok || !isList {
		return "", fmt.Errorf("the payload is no object with a verdicts list (obs's src/obs/answers.schema.json)")
	}
	var blocks []string
	for number, v := range list(verdicts) {
		verdict, isObject := v.(pyjson.Object)
		comment, isText := verdict.Value("comment").(string)
		commented := isText && strings.TrimSpace(comment) != ""
		if _, has := verdict.Get("chapter"); !isObject || !has || !(truthy(verdict.Value("verdict")) || commented) {
			return "", fmt.Errorf("verdict %d has no chapter, or neither a verdict nor a comment", number+1)
		}
		// An entry with a comment and no verdict answers nothing: the decision is still open.
		said := "comment"
		if truthy(verdict.Value("verdict")) {
			said = str(verdict.Value("verdict"))
		}
		head := str(verdict.Value("chapter")) + ": " + said
		if pick := object(verdict.Value("pick")); truthy(verdict.Value("pick")) {
			head += fmt.Sprintf(" %s (figure %s)", str(pick.Value("option")), str(pick.Value("figure")))
		}
		lines := []string{head}
		if truthy(verdict.Value("comment")) {
			lines = append(lines, "comment: "+str(verdict.Value("comment")))
		}
		for _, figure := range sortedPairs(object(verdict.Value("figures"))) {
			lines = append(lines, changes(figure.Key, object(figure.Value))...)
		}
		blocks = append(blocks, strings.Join(lines, "\n  "))
	}
	if len(blocks) == 0 {
		return "no verdicts", nil
	}
	return strings.Join(blocks, "\n"), nil
}

// Answers is `deck answers`: it prints the summary of the answers file path, then, with record,
// builds that folder again with the answers into destination, closed unless state says otherwise.
func (b *Builder) Answers(ctx context.Context, path, record, destination, state string) int {
	data, err := os.ReadFile(path)
	var text string
	if err == nil {
		var payload any
		if payload, err = pyjson.Decode(string(data)); err == nil {
			text, err = Summary(payload)
		}
	}
	if err != nil {
		fmt.Fprintf(b.Stderr, "deck: %s: %v\n", path, err)
		return 1
	}
	fmt.Fprintln(b.Stdout, text)
	if record == "" {
		return 0
	}
	return b.Build(ctx, Options{Folder: record, Destination: destination, Answers: path, State: state, Asks: true})
}
