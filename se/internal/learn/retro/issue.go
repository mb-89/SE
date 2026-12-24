package retro

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// This file carries the decisions of a retro to the person and their answers back (PG12). The person decides in an issue, as
// they do for everything else: the issue has a row for each decision, and a key or a comment there is the answer.

// Said is a comment that the person wrote on the issue.
type Said struct {
	URL, Body string
	At        time.Time
}

// Reply is an answer to one decision of the newest retro.
type Reply struct {
	ID string
	Answer
}

// Ref names the decision of the retro with its text as it is now. The issue holds it, so an answer to an older text is none.
func (d Decision) Ref(retro int) string { return Name(retro, d.ID) + "@" + d.Version(retro) }

// Rows gives the open points of the issue in which the person decides: a row for each decision. What was measured stays in
// the report on this machine, for the issue can be public.
func Rows(retro int, ds []Decision) string {
	cell := strings.NewReplacer("|", "/", "\n", " ")
	var s strings.Builder
	s.WriteString("| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |\n| --- | --- | --- | --- | --- | --- | --- |\n")
	for i, d := range ds {
		if d.ID == AnythingElse || d.Decided() {
			continue
		}
		var found []string
		for _, f := range d.Findings {
			found = append(found, f.What)
		}
		fmt.Fprintf(&s, "| OP%d | %s | Found: %s. The retro names it %s. | decision | The retro only proposes; what SE changes is the person's to decide. | %s | |\n",
			i+1, cell.Replace(d.Title), cell.Replace(strings.Join(found, ", ")), d.Ref(retro), cell.Replace(strings.Join(append([]string{d.Says}, d.ways()...), " ")))
	}
	return s.String()
}

// Asks gives the text that asks every decision of ds, decided or not: that of a chat, which has no issue.
func Asks(retro int, ds []Decision) string {
	var refs []string
	for _, d := range ds {
		refs = append(refs, d.Ref(retro))
	}
	return strings.Join(refs, "\n")
}

// Open gives a line for each decision that still waits, with the number by which the person names it.
func Open(ds []Decision) []string {
	var out []string
	for i, d := range ds {
		if d.ID != AnythingElse && !d.Decided() {
			out = append(out, Titled(i+1, d))
		}
	}
	return out
}

// Questions gives the open decisions for a chat: each with its number, what a yes does, and its options.
func Questions(ds []Decision) string {
	var s strings.Builder
	for i, d := range ds {
		if d.ID == AnythingElse || d.Decided() {
			continue
		}
		s.WriteString(Titled(i+1, d) + ": " + strings.Join(append([]string{d.Says}, d.ways()...), " ") + "\n")
		for _, f := range d.Findings {
			if len(d.Options) == 0 { // the options say what is done
				s.WriteString("  - " + f.What + ": " + f.Evidence + "; " + f.Action + "\n")
			}
		}
	}
	return s.String()
}

// ways gives the options of the decision in words.
func (d Decision) ways() []string {
	var out []string
	for _, o := range d.Options {
		way := o.ID + ": " + o.Text
		if o.ID == d.Suggest {
			way += " (recommended)"
		}
		out = append(out, way)
	}
	return out
}

// NoteQuestions names for a chat the notes of a report that have no answer, each with the number by which the person answers it. A note
// is private: the agent gets no text of one, and the person reads it in the report. A note keeps its number when another one has its answer.
func NoteQuestions(ns []Noted) string {
	var open []string
	for i, n := range ns {
		if n.Became == "" {
			open = append(open, fmt.Sprintf("note %d (%s)", i+1, n.ID))
		}
	}
	if len(open) == 0 {
		return ""
	}
	return "Notes with no answer yet, whose words the person reads in the chapter Your notes of the report: " + strings.Join(open, ", ") + "\n"
}

var noteLine = regexp.MustCompile(`(?i)^\s*(?:[-*]\s+)?(?:note\s+(\d+)|(n-[0-9a-f]+))\s*[:.)–—-]?\s+(\S.*)$`)

// OnNotes takes the lines that answer a note of ns with no answer yet out of words: it gives, by the id of the note, what the person said of
// it, and the words that are left. A line that names no such note is left as it is.
func OnNotes(ns []Noted, words string) (became map[string]string, rest string) {
	became = map[string]string{}
	var left []string
	for _, l := range strings.Split(words, "\n") {
		i := -1
		m := noteLine.FindStringSubmatch(l)
		if m != nil {
			n, _ := strconv.Atoi(m[1])
			i = slices.IndexFunc(ns, func(o Noted) bool { return strings.EqualFold(o.ID, m[2]) })
			if n >= 1 && n <= len(ns) {
				i = n - 1
			}
		}
		if i < 0 || ns[i].Became != "" {
			left = append(left, l)
			continue
		}
		became[ns[i].ID] = "you said through the session: " + strings.TrimSpace(m[3])
	}
	return became, strings.TrimSpace(strings.Join(left, "\n"))
}

// Numbered gives words with the number of the one decision of ds that is open, where the person named none and the words begin
// with an answer to it: yes, no, or one of its options.
func Numbered(ds []Decision, words string) string {
	if len(Open(ds)) != 1 || strings.Contains(strings.TrimSpace(words), "\n") || numbers.MatchString(words) {
		return words
	}
	i := slices.IndexFunc(ds, func(d Decision) bool { return d.ID != AnythingElse && !d.Decided() })
	if ds[i].word(words).Act == AskBack {
		return words
	}
	return fmt.Sprintf("%d %s", i+1, strings.TrimSpace(words))
}

// Unread says that words are no answer to the decision, and in which form SE reads one.
func (d Decision) Unread(number int) string {
	said := []string{fmt.Sprintf("%d yes", number), fmt.Sprintf("%d no", number)}
	for _, o := range d.Options {
		said = append(said, fmt.Sprintf("%d %s", number, o.ID))
	}
	if len(d.Options) > 0 && d.Suggest == "" {
		said = said[1:]
	}
	return "It stays open, for SE reads no answer in these words. When they are one, give it as " + strings.Join(said, " or ") +
		", with the words after it; when they are a question, answer it, and ask again."
}

var (
	answerMark = regexp.MustCompile(`(?s)<!--\s*se:answer\s*(\{.*?\})\s*-->`)
	numbers    = regexp.MustCompile(`(?i)^\s*(?:[-*]\s+)?(?:decision\s+|OP)?(\d+)\s*[:.)–—-]?\s+(\S.*)$`)
	// one word for every decision, alone on its line: yes, no to all, bless the rest
	every  = regexp.MustCompile(`(?i)^(?:yes|no|bless(?:ed)?|declined?)(?:,?\s+(?:to\s+|for\s+)?(?:all|everything|each|(?:all\s+)?the\s+(?:rest|others))(?:\s+of\s+(?:them|it))?)?\s*[.!]*$`)
	listed = regexp.MustCompile(`^(?:\*\*.*\*\*.*|- [A-Z]+\d+: .*)$`) // the head and the rows that the cockpit writes under its mark
)

// Answers reads what the person said on the issue with the text body: for each decision that the issue asks, its newest
// answer. What names no decision answers the last question.
func Answers(retro int, ds []Decision, body string, said []Said) []Reply {
	if !slices.ContainsFunc(ds, func(d Decision) bool { return d.ID != AnythingElse && strings.Contains(body, d.Ref(retro)) }) {
		return nil // the issue of another retro, or of something else
	}
	got := map[string]Answer{}
	for _, c := range slices.SortedStableFunc(slices.Values(said), func(a, b Said) int { return a.At.Compare(b.At) }) {
		put := func(i int, a Answer) {
			if i < 0 || i >= len(ds) || ds[i].ID != AnythingElse && !strings.Contains(body, ds[i].Ref(retro)) {
				return // the issue does not ask it
			}
			a.At, a.Source, a.Version = c.At, c.URL, ds[i].Version(retro)
			got[ds[i].ID] = a
		}
		var key struct {
			Act   string
			Lines map[string]string
			Notes map[string]string
		}
		text := c.Body
		if m := answerMark.FindStringSubmatch(text); m != nil && json.Unmarshal([]byte(m[1]), &key) == nil {
			text = answerMark.ReplaceAllString(text, "")
			for i, d := range ds {
				id := "OP" + strconv.Itoa(i+1)
				act, named := key.Lines[id]
				if !named && key.Act == Bless {
					act = Bless
				}
				note := strings.TrimSpace(key.Notes[id])
				switch {
				case d.ID == AnythingElse:
				case act == Bless && note == "":
					put(i, Answer{Act: Bless})
				case act == Bless:
					a := d.word(note)
					if a.Act != Pick {
						a = Answer{Act: Bless, Text: note}
					}
					put(i, a)
				case act != "" && note == "":
					put(i, Answer{Act: AskBack, Text: "sent back without words"})
				case act != "":
					put(i, d.word(note))
				}
			}
		}
		var rest, all []string
		for _, l := range strings.Split(text, "\n") {
			l = strings.TrimSpace(l)
			if key.Act == "" && every.MatchString(l) {
				all = append(all, l)
				continue
			}
			if m := numbers.FindStringSubmatch(l); m != nil && key.Act == "" {
				if n, _ := strconv.Atoi(m[1]); n >= 1 && n < len(ds) {
					put(n-1, ds[n-1].word(m[2]))
					continue
				}
			}
			if l != "" && !(key.Act != "" && listed.MatchString(l)) {
				rest = append(rest, l)
			}
		}
		for _, l := range all {
			for i, d := range ds {
				if a := got[d.ID]; d.ID != AnythingElse && (a.Act == "" || a.Act == AskBack) { // its own answer counts more
					put(i, d.word(l))
				}
			}
		}
		if len(rest) > 0 {
			put(len(ds)-1, Answer{Text: strings.Join(rest, "\n")})
		}
	}
	var out []Reply
	for _, d := range ds {
		if a, ok := got[d.ID]; ok {
			out = append(out, Reply{d.ID, a})
		}
	}
	return out
}

// word reads the words of the person on the decision: yes, no, or one of its options at the start. Anything else is a word
// back to the session, and the decision stays open.
func (d Decision) word(text string) Answer {
	text = strings.TrimSpace(text)
	first := strings.Trim(strings.ToLower(strings.Fields(text + " .")[0]), ",.;:!")
	for _, o := range d.Options {
		if first == strings.ToLower(o.ID) {
			return Answer{Act: Pick, Option: o.ID, Text: text}
		}
	}
	switch first {
	case "yes", "bless", "blessed":
		return Answer{Act: Bless, Text: text}
	case "no", "decline", "declined":
		return Answer{Act: Decline, Text: text}
	}
	return Answer{Act: AskBack, Text: text}
}
