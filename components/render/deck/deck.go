// Package deck brings decisions to the person as one standalone deck: it builds a folder of
// decision notes with obs and reads the person's answers (`se render deck build` and `se render
// deck answers`). The decision skill (src/skills/decision/SKILL.md) says when to use it; this
// package owns what each command does.
//
// build FOLDER --destination HTML [--host HOST] [--state STATE] [--answers ANSWERS]: FOLDER holds
// the decision notes and their manifest (obs's `manifest.md`, or what the folder's cfg.json names).
// obs parses them, then builds them into one HTML artifact, with SE's answers bundle (Bundle,
// deck_answers.js) as its trusted runtime bundle, in obs's screens layout (one chapter per phone
// screen) unless the manifest sets `obsHtml.layout`. A chapter asks for a bless (`obs: {bless:
// pending}`) or is a record: what was decided without the person, or their tasks. Every chapter that
// asks is a decision note, so no deck brings a prose decision. It fails on a deck where no chapter
// asks, on a chapter that asks without a `pugh` fence, on a decision (a `pugh` fence) that does not
// ask, outside a record built with the answers, on a decision without `## Current situation`, `##
// The problem` and `## What others do`, in that order, before its fence (the decision skill's note
// shape), on a chapter that asks and opens with a stock phrase, and on any obs warning. It writes the
// obs Document the deck was built from beside it, `<deck>.document.json` (its chapters, their
// versions and answers): read that, never the built page. It warns, building all the same, of each
// option without `success`, each mark off the datum without `because` (the decision skill's fence
// fields) and each option whose text names another option by its key or short name (the decision
// skill: only the matrix compares them), naming the note and the option. It builds with obs-html's
// passing line after Send on for four seconds (BriefNoticeMilliseconds, obs's
// `artifact.reading.briefNoticeMilliseconds`), set in the vault copy's cfg.json beside the folder's
// own keys; a value the folder's cfg.json sets wins, so 0 turns it off there.
//
// HOST (Hosts) is the host the answers go back to, written into the deck's data, where the answers
// bundle picks its adapter (the bundle's header owns each): `claude-app`, `claude-code`, `copilot`,
// or `local`, obs-html's own sinks; without it, the host this command runs under (DefaultHost). In
// the Claude app, publish the deck with the Artifact tool and `capabilities: {artifact: {},
// comments: {}, downloads: true}`: the full-form `comments` lets Send send the answers to Claude as
// a comment, which wakes the watching session, and `artifact` lets it also save answers.json (the
// record the session reads). Send succeeds when either works; a deck published without them shows
// the answers as text to copy. `downloads` keeps obs-html's file offers (its download and export
// links) working, which without it do nothing (obs-html's spec/capabilities/file-offers.md). The
// bundle's header owns how Send uses them and how the reader is told.
//
// STATE (States) is whether anyone still listens for the deck's answers, written into the deck's
// data, where the answers bundle shows it on every page: `open`, a new deck, watched from its first
// publish, whose Send reaches the host; `closed`, decided or superseded and no longer watched, whose
// Send says that its answers reach no one. Built with ANSWERS, the deck is their record and shows
// them on its pages; the state is then `closed` unless STATE says otherwise, else `open`.
//
// answers ANSWERS [--record FOLDER --destination HTML] [--state STATE]: prints, per decision, what to
// act on: the verdict, the picked option, the comment and the weights, marks, vetoes, lifted vetoes,
// datum and rulings the person changed. An entry with a comment and no verdict reads `<chapter>:
// comment`: the decision is still open. With --record it also builds FOLDER again with the answers
// (obs-document --answers): that artifact is the decision's record, closed unless --state says
// otherwise.
//
// The answers payload's fields are owned by obs's src/obs/answers.schema.json. Exit code 0: done; 1:
// the build failed, obs warned, no chapter or no decision asks for a bless, a chapter that asks is no
// decision note, the answers are malformed, or a decision does not explain its problem and how others
// solve it before its options; 2: a setup error.
package deck

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"se/components/hosts"
	"se/components/render/obs"
	"se/components/render/pyjson"
	"se/components/template"
)

// Bundle is SE's answers bundle, the deck's trusted runtime bundle (its header owns what it does).
//
//go:embed deck_answers.js
var Bundle string

// BundleID is the id deck_answers.js registers with, and BundleFile the vault file it is written to.
const (
	BundleID   = "se-answers"
	BundleFile = BundleID + ".js"
)

// BriefNoticeMilliseconds is how long obs-html's passing line after Send ("Sent to Claude.") shows on
// SE's decks (obs-html's spec/artifact-ui.md, Dock menu: `artifact.reading.briefNoticeMilliseconds`,
// default 0, off).
const BriefNoticeMilliseconds = 4000

// Hosts are the hosts a deck's answers go back to, one adapter each in the answers bundle (its
// header): the Claude app, Claude Code, Copilot, and `local`, which leaves obs-html's own sinks.
var Hosts = []string{"claude-app", "claude-code", "copilot", "local"}

// States are a deck's states, in the deck's data where the answers bundle shows them on every page:
// `open`, whose answers reach the host, and `closed`, whose answers reach no one.
var States = []string{"open", "closed"}

// DefaultHost is the host a deck built under the environment lookup sends its answers to, by the
// host table's marks (scripts/hosts.sh of SE's checkout se): Copilot where its hook file names it,
// the Claude app in Claude's cloud, Claude Code where it started the process, else `local`.
func DefaultHost(se string, lookup hosts.Lookup) string {
	table, err := hosts.Read(filepath.Join(se, "scripts", "hosts.sh"))
	if err != nil {
		return "local"
	}
	if named := table["SE_HOOK_HOSTS"]; len(named) > 0 {
		if v, _ := lookup(named[0]); v == "copilot" {
			return "copilot"
		}
	}
	for _, cloud := range table.Marked("SE_CLOUD_MARKS", lookup) {
		if cloud == "claude" {
			return "claude-app"
		}
	}
	if found := table.Marked("SE_HOST_MARKS", lookup); len(found) > 0 && found[0] == "claude" {
		return "claude-code"
	}
	return "local"
}

// DocumentPath is where Build writes the obs Document a deck at destination was built from:
// `<deck>.document.json`.
func DocumentPath(destination string) string {
	return strings.TrimSuffix(destination, filepath.Ext(destination)) + ".document.json"
}

// Options are one build's: the folder of notes, the HTML file, the answers it is the record of, the
// host (Hosts; "" the one this runs under), the state (States; "" closed with answers, else open),
// whether a deck where no chapter asks is refused (Asks), and whether it quotes rather than authors
// its text (Quoted: the warnings obs.Quoted names refuse nothing).
type Options struct {
	Folder, Destination, Answers, Host, State string
	Asks, Quoted                              bool
}

// Builder is what a build runs on: SE's checkout, the obs door, the environment's lookup and where
// it prints.
type Builder struct {
	SE             string
	Door           *obs.Door
	Lookup         hosts.Lookup
	Stdout, Stderr io.Writer
}

// Build builds o.Folder into o.Destination with the answers bundle for its host in its state; with
// answers, the record. obs parses the notes into a Document first; its chapters decide the refusals
// and give the bundle its data. Exit code 0, 1 refused or failed, 2 a setup error.
func (b *Builder) Build(ctx context.Context, o Options) int {
	if o.Host == "" {
		o.Host = DefaultHost(b.SE, b.Lookup)
	}
	if o.State == "" {
		o.State = "open"
		if o.Answers != "" {
			o.State = "closed"
		}
	}
	if !in(States, o.State) {
		fmt.Fprintf(b.Stderr, "deck: --state %s is none of %s\n", o.State, strings.Join(States, ", "))
		return 2
	}
	if !in(Hosts, o.Host) {
		fmt.Fprintf(b.Stderr, "deck: --host %s is none of %s\n", o.Host, strings.Join(Hosts, ", "))
		return 2
	}
	if info, err := os.Stat(o.Folder); err != nil || !info.IsDir() {
		fmt.Fprintf(b.Stderr, "deck: %s is no folder of decision notes\n", o.Folder)
		return 2
	}
	if _, err := os.Stat(filepath.Join(o.Folder, BundleFile)); err == nil {
		fmt.Fprintf(b.Stderr, "deck: %s is se's bundle name; rename that file\n", filepath.Join(o.Folder, BundleFile))
		return 1
	}
	sections, err := Sections(b.SE)
	if err != nil {
		fmt.Fprintf(b.Stderr, "deck: %v\n", err)
		return 2
	}
	dir, err := b.Door.Dir(ctx)
	if err != nil {
		fmt.Fprintf(b.Stderr, "deck: %v\n", err)
		return 2
	}
	destination, _ := filepath.Abs(o.Destination)
	var recorded []string
	if o.Answers != "" {
		answers, _ := filepath.Abs(o.Answers)
		recorded = []string{"--answers", answers}
	}
	written := DocumentPath(destination)
	scratch, err := os.MkdirTemp("", "deck-")
	if err != nil {
		fmt.Fprintf(b.Stderr, "deck: %v\n", err)
		return 2
	}
	defer os.RemoveAll(scratch)
	vault := filepath.Join(scratch, filepath.Base(filepath.Clean(o.Folder)))
	if err := copyTree(o.Folder, vault); err != nil {
		fmt.Fprintf(b.Stderr, "deck: %v\n", err)
		return 2
	}
	if err := screens(vault); err != nil {
		fmt.Fprintf(b.Stderr, "deck: %v\n", err)
		return 2
	}
	if err := settings(vault); err != nil {
		fmt.Fprintf(b.Stderr, "deck: %v\n", err)
		return 2
	}
	parsed := filepath.Join(scratch, "document.json")
	var allowed []string
	if o.Quoted {
		allowed = obs.Quoted
	}
	run := obs.Options{Tool: "deck", Allowed: allowed}
	parse := obs.Options{Tool: "deck", Allowed: allowed, NoAdapter: true}
	if code := b.Door.Document(ctx, dir, append([]string{"--source", vault, "--document", parsed}, recorded...), parse); code != 0 {
		return code
	}
	data, err := os.ReadFile(parsed)
	if err != nil {
		fmt.Fprintf(b.Stderr, "deck: obs wrote no Document: %v\n", err)
		return 1
	}
	document, err := pyjson.Decode(string(data))
	if err != nil {
		fmt.Fprintf(b.Stderr, "deck: obs's Document does not read: %v\n", err)
		return 1
	}
	doc, _ := document.(pyjson.Object)
	chapters := list(doc.Value("chapters"))
	for _, warning := range Warnings(chapters) {
		fmt.Fprintf(b.Stderr, "deck: warning: %s\n", warning)
	}
	if refusal := Refusal(chapters, sections, o.Answers != "", o.Asks); refusal != "" {
		os.Remove(destination)
		os.Remove(written)
		fmt.Fprintf(b.Stderr, "deck: %s\n", refusal)
		return 1
	}
	if err := os.WriteFile(filepath.Join(vault, BundleFile), []byte(BundleText(doc, o.Host, o.State)), 0o644); err != nil {
		fmt.Fprintf(b.Stderr, "deck: %v\n", err)
		return 2
	}
	args := append([]string{"--source", vault, "--document", parsed, "--destination", destination,
		"--adapter-option", "trusted-runtime-bundle=" + BundleID + "=" + BundleFile}, recorded...)
	if code := b.Door.Document(ctx, dir, args, run); code != 0 {
		return code
	}
	data, err = os.ReadFile(parsed)
	if err == nil {
		err = os.WriteFile(written, data, 0o644)
	}
	if err != nil {
		fmt.Fprintf(b.Stderr, "deck: %v\n", err)
		return 1
	}
	fmt.Fprintf(b.Stdout, "deck: built %s, its Document %s\n", o.Destination, DocumentPath(o.Destination))
	return 0
}

// BundleText is the answers bundle with the deck's own data in front, `globalThis.seDeck`: the
// deck's title, its decisions (the ids of the chapters with a `pugh` fence), the host whose adapter
// takes the answers and the deck's state; deck_answers.js reads them.
func BundleText(document pyjson.Object, host, state string) string {
	manifest, _ := document.Value("manifest").(pyjson.Object)
	decisions := []any{}
	for _, chapter := range list(document.Value("chapters")) {
		c, _ := chapter.(pyjson.Object)
		if HoldsPugh(list(c.Value("content"))) {
			decisions = append(decisions, c.Value("id"))
		}
	}
	data := pyjson.Object{{Key: "title", Value: manifest.Value("title")}, {Key: "decisions", Value: decisions},
		{Key: "host", Value: host}, {Key: "state", Value: state}}
	// JSON in a script: "<" escaped, so no "</script" or "<!--" ends or changes it.
	text := strings.ReplaceAll(pyjson.Compact(data), "<", `\u003c`)
	return "globalThis.seDeck = Object.freeze(" + text + ");\n" + Bundle
}

// BriefNotice is a deck folder's cfg.json text with `artifact.reading.briefNoticeMilliseconds` set
// to BriefNoticeMilliseconds; nil (no file) gives a file holding that key alone. Every other key is
// kept, and a value the folder sets itself wins (0 turns the line off for that deck). Text that is no
// JSON, no object, or holds no object at `artifact` or `artifact.reading` comes back as it is, so obs
// names what is wrong with it.
func BriefNotice(text *string) *string {
	config := pyjson.Object{}
	if text != nil {
		value, err := pyjson.Decode(*text)
		object, ok := value.(pyjson.Object)
		if err != nil || !ok {
			return text
		}
		config = object
	}
	artifact, ok := config.SetDefault("artifact", pyjson.Object{}).(pyjson.Object)
	if !ok {
		return text
	}
	reading, ok := artifact.SetDefault("reading", pyjson.Object{}).(pyjson.Object)
	if !ok {
		return text
	}
	reading.SetDefault("briefNoticeMilliseconds", BriefNoticeMilliseconds)
	artifact.Set("reading", reading)
	config.Set("artifact", artifact)
	merged := pyjson.Dumps(config, pyjson.Options{Indent: 2}) + "\n"
	return &merged
}

// settings gives the vault copy's cfg.json the passing line's time (BriefNotice): obs-document
// carries that file in the Document (`projectConfig`), which is how obs-html's settings reach a deck.
func settings(vault string) error {
	path := filepath.Join(vault, "cfg.json")
	var text *string
	if data, err := os.ReadFile(path); err == nil {
		s := string(data)
		text = &s
	}
	merged := BriefNotice(text)
	if merged == nil || (text != nil && *merged == *text) {
		return nil
	}
	return os.WriteFile(path, []byte(*merged), 0o644)
}

var (
	obsHTMLKey = regexp.MustCompile(`^obsHtml\s*:`)
	layoutKey  = regexp.MustCompile(`[{,]\s*layout\s*:`)
	openBrace  = regexp.MustCompile(`\{\s*`)
	indentOf   = regexp.MustCompile(`^\s*`)
)

// manifestName is the manifest the vault's cfg.json names (`input.manifestFilename`), else manifest.md.
func manifestName(vault string) string {
	data, err := os.ReadFile(filepath.Join(vault, "cfg.json"))
	if err != nil {
		return "manifest.md"
	}
	value, err := pyjson.Decode(string(data))
	config, ok := value.(pyjson.Object)
	if err != nil || !ok {
		return "manifest.md"
	}
	input, _ := config.Value("input").(pyjson.Object)
	if name, ok := input.Value("manifestFilename").(string); ok {
		return name
	}
	return "manifest.md"
}

// Screens is a manifest's text with `obsHtml.layout: screens`, the phone view of one chapter per
// screen (obs-html's spec/input-model.md, Author presentation), unless its frontmatter sets a layout.
func Screens(text string) string {
	lines := strings.Split(text, "\n")
	closed := false
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" {
			closed = true
			break
		}
	}
	if strings.TrimSpace(lines[0]) != "---" || !closed {
		return strings.Join(append([]string{"---", "obsHtml: {layout: screens}", "---"}, lines...), "\n")
	}
	end := 1
	for strings.TrimSpace(lines[end]) != "---" {
		end++
	}
	start := -1
	for n := 1; n < end; n++ {
		if obsHTMLKey.MatchString(lines[n]) {
			start = n
			break
		}
	}
	if start < 0 {
		return strings.Join(insert(lines, end, "obsHtml: {layout: screens}"), "\n")
	}
	_, value, _ := strings.Cut(lines[start], ":")
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "{") {
		if !layoutKey.MatchString(value) {
			rest := "layout: screens, "
			if strings.HasPrefix(strings.TrimSpace(value[1:]), "}") {
				rest = "layout: screens"
			}
			at := openBrace.FindStringIndex(lines[start])
			lines[start] = lines[start][:at[0]] + "{" + rest + lines[start][at[1]:]
		}
		return strings.Join(lines, "\n")
	}
	var children []string
	for _, line := range lines[start+1 : end] {
		if strings.TrimSpace(line) != "" && line[0] != ' ' && line[0] != '\t' {
			break
		}
		if strings.TrimSpace(line) != "" {
			children = append(children, line)
		}
	}
	indent := "  "
	if len(children) > 0 {
		indent = indentOf.FindString(children[0])
	}
	own := regexp.MustCompile("^" + regexp.QuoteMeta(indent) + `layout\s*:`)
	for _, line := range children {
		if own.MatchString(line) {
			return strings.Join(lines, "\n")
		}
	}
	return strings.Join(insert(lines, start+1, indent+"layout: screens"), "\n")
}

func insert(lines []string, at int, line string) []string {
	out := append([]string{}, lines[:at]...)
	out = append(out, line)
	return append(out, lines[at:]...)
}

// screens gives the vault's manifest its screens layout (Screens); a missing manifest obs names.
func screens(vault string) error {
	path := filepath.Join(vault, manifestName(vault))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return os.WriteFile(path, []byte(Screens(string(data))), 0o644)
}

// list is a JSON array's items, none where v is no array.
func list(v any) []any { items, _ := v.([]any); return items }

func object(v any) pyjson.Object { o, _ := v.(pyjson.Object); return o }

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// HoldsPugh is whether Document nodes hold a `pugh` fence, at any depth.
func HoldsPugh(nodes []any) bool {
	for _, n := range nodes {
		node := object(n)
		if node.Value("type") == "pugh" || HoldsPugh(list(node.Value("children"))) {
			return true
		}
	}
	return false
}

// matrices are the matrices of the `pugh` fences in nodes, in order.
func matrices(nodes []any) []pyjson.Object {
	var found []pyjson.Object
	for _, n := range nodes {
		node := object(n)
		if node.Value("type") == "pugh" {
			found = append(found, object(object(node.Value("attrs")).Value("matrix")))
		} else {
			found = append(found, matrices(list(node.Value("children")))...)
		}
	}
	return found
}

func letter(index int) string { return string(rune('A' + index)) }

// Warnings are each option that names another (CrossNames), each option without `success` and each
// mark off the datum without `because`, what the decision skill asks of the fence, as `<note>,
// option <letter>: <what is wrong>`.
func Warnings(chapters []any) []string {
	var warnings []string
	for _, c := range chapters {
		chapter := object(c)
		id := str(chapter.Value("id"))
		for _, matrix := range matrices(list(chapter.Value("content"))) {
			candidates := list(matrix.Value("candidates"))
			warnings = append(warnings, CrossNames(id, candidates)...)
			datum := list(object(matrix.Value("datum")).Value("prefer"))
			for index, o := range candidates {
				option := object(o)
				where := fmt.Sprintf("%s, option %s", id, letter(index))
				if !truthy(option.Value("success")) {
					warnings = append(warnings, where+": no `success`, its success criterion")
				}
				if len(datum) > 0 && datum[0] == option.Value("key") {
					continue // The datum is marked against itself: its marks need no reason.
				}
				for _, mark := range object(option.Value("marks")) {
					reason, isMap := mark.Value.(pyjson.Object)
					if !isMap || !truthy(reason.Value("because")) {
						warnings = append(warnings, fmt.Sprintf("%s: the mark on `%s` has no `because`, its reason", where, mark.Key))
					}
				}
			}
		}
	}
	return warnings
}

// truthy is Python's truth of a JSON value.
func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case string:
		return t != ""
	case []any:
		return len(t) > 0
	case pyjson.Object:
		return len(t) > 0
	}
	return str(v) != "0" && str(v) != "0.0"
}

// CrossNames are each option whose text names another option by its key or short name, as `<note>,
// option <letter>: it names option <letter> (`<name>`)`: deciding for one already decides against the
// rest, and only the matrix compares them (src/skills/decision/SKILL.md). A text is the option's
// label, what, wins, losses, success and its marks' reasons; a name is matched as a whole word in any
// case, and one of a single character, which reads as a word, is not.
func CrossNames(chapter string, candidates []any) []string {
	names := func(option pyjson.Object) []string {
		var found []string
		seen := map[string]bool{}
		for _, field := range []string{"key", "short"} {
			name := strings.TrimSpace(str(option.Value(field)))
			if len([]rune(name)) > 1 && !seen[strings.ToLower(name)] {
				seen[strings.ToLower(name)] = true
				found = append(found, name)
			}
		}
		return found
	}
	texts := func(option pyjson.Object) string {
		var parts []string
		for _, field := range []string{"label", "what", "wins", "losses", "success"} {
			if truthy(option.Value(field)) {
				parts = append(parts, str(option.Value(field)))
			}
		}
		for _, mark := range object(option.Value("marks")) {
			if reason, ok := mark.Value.(pyjson.Object); ok && truthy(reason.Value("because")) {
				parts = append(parts, str(reason.Value("because")))
			}
		}
		return strings.Join(parts, "\n")
	}
	var warnings []string
	for index, o := range candidates {
		text := texts(object(o))
		for otherIndex, other := range candidates {
			if otherIndex == index {
				continue
			}
			var named []string
			for _, name := range names(object(other)) {
				if wholeWord(text, name) {
					named = append(named, "`"+name+"`")
				}
			}
			if len(named) > 0 {
				warnings = append(warnings, fmt.Sprintf("%s, option %s: it names option %s (%s); an option says only what it is, the matrix compares them",
					chapter, letter(index), letter(otherIndex), strings.Join(named, ", ")))
			}
		}
	}
	return warnings
}

func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }

// wholeWord is whether text holds name in any case with no word character on either side, as
// Python's `(?<!\w)name(?!\w)` searches with IGNORECASE.
func wholeWord(text, name string) bool {
	runes, want := []rune(text), []rune(name)
	for i := 0; i+len(want) <= len(runes); i++ {
		same := true
		for j, r := range want {
			if unicode.ToLower(runes[i+j]) != unicode.ToLower(r) {
				same = false
				break
			}
		}
		if same && (i == 0 || !isWord(runes[i-1])) && (i+len(want) == len(runes) || !isWord(runes[i+len(want)])) {
			return true
		}
	}
	return false
}

// Sections are the `##` sections a decision note writes before its `pugh` fence, in order: the
// headings of the decision template's fields listed before its options node (templates/decision.md
// of SE's checkout se).
func Sections(se string) ([]string, error) {
	catalog, err := template.LoadFolder(filepath.Join(se, template.TemplatesFolder), template.SERepository)
	if err != nil {
		return nil, err
	}
	decision, ok := catalog["decision"]
	if !ok {
		return nil, fmt.Errorf("templates: no template decision in %s", filepath.Join(se, template.TemplatesFolder))
	}
	var headings []string
	for _, f := range decision.Fields {
		if f.Fence != "" {
			break
		}
		headings = append(headings, f.Heading)
	}
	return headings, nil
}

func namedSections(sections []string) string {
	var named []string
	for _, s := range sections {
		named = append(named, "`## "+s+"`")
	}
	if len(named) < 2 {
		return strings.Join(named, "")
	}
	return strings.Join(named[:len(named)-1], ", ") + " and " + named[len(named)-1]
}

func nodeText(node pyjson.Object) string {
	text := str(node.Value("text"))
	for _, child := range list(node.Value("children")) {
		text += nodeText(object(child))
	}
	return text
}

// explains is whether the `##` sections before the chapter's first `pugh` fence include sections, in order.
func explains(content []any, sections []string) bool {
	var headings []string
	for _, n := range content {
		node := object(n)
		if HoldsPugh([]any{n}) {
			break
		}
		if node.Value("type") == "section" && str(object(node.Value("attrs")).Value("level")) == "2" {
			var text string
			for _, child := range list(node.Value("children")) {
				text += str(object(child).Value("text"))
			}
			headings = append(headings, strings.TrimSpace(text))
		}
	}
	at := 0
	for _, section := range sections {
		found := false
		for at < len(headings) {
			at++
			if headings[at-1] == section {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// StockOpenings are openings a chapter that asks the person may not start with (SE#1826,
// requirement 10): it opens with its current situation in plain technical English. Matched in any
// case at the start of its first paragraph.
var StockOpenings = []string{"this is one case of", "this is one instance of", "this is a case of"}

// opening is the text of the first paragraph in nodes, in document order; "" without one.
func opening(nodes []any) string {
	for _, n := range nodes {
		node := object(n)
		if node.Value("type") == "paragraph" {
			return strings.Join(strings.Fields(nodeText(node)), " ")
		}
		if found := opening(list(node.Value("children"))); found != "" {
			return found
		}
	}
	return ""
}

func asks(chapter pyjson.Object) bool { _, ok := chapter.Get("bless"); return ok }

// Refusal is why the deck's chapters are refused, "" where they pass: a chapter that asks for a bless
// and is no decision note (no `pugh` fence: a prose decision, overhaul #1993 finding 3), a decision
// that asks for no bless, unless the build recorded the answers, a decision that does not explain its
// problem before its options, a chapter asking for a bless that opens with a stock phrase
// (StockOpenings), or, where wanted, no chapter that asks.
func Refusal(chapters []any, sections []string, recorded, wanted bool) string {
	remedy := "give each decision note `obs: {bless: pending}` in its frontmatter"
	var prose, silent, unexplained, stock []string
	any := false
	for _, c := range chapters {
		chapter := object(c)
		id := str(chapter.Value("id"))
		decision := HoldsPugh(list(chapter.Value("content")))
		if asks(chapter) {
			any = true
			if !decision {
				prose = append(prose, id)
			}
			lower := strings.ToLower(opening(list(chapter.Value("content"))))
			for _, phrase := range StockOpenings {
				if strings.HasPrefix(lower, phrase) {
					stock = append(stock, id)
					break
				}
			}
		}
		if decision {
			if !recorded && !asks(chapter) {
				silent = append(silent, id)
			}
			if !explains(list(chapter.Value("content")), sections) {
				unexplained = append(unexplained, id)
			}
		}
	}
	switch {
	case len(prose) > 0:
		return fmt.Sprintf("chapter(s) %s ask for a bless without a decision note; write each as one, %s and then its options as a `pugh` fence "+
			"(the decision skill's note shape, src/skills/decision/SKILL.md, and templates/decision.md), or drop its bless to make it a record",
			strings.Join(prose, ", "), namedSections(sections))
	case len(silent) > 0:
		return fmt.Sprintf("decision(s) %s ask for no bless; %s, or build it as a record with `se render deck answers --record`", strings.Join(silent, ", "), remedy)
	case len(unexplained) > 0:
		return fmt.Sprintf("decision(s) %s do not explain the problem before the options; write %s before the `pugh` fence, as the decision skill's note shape "+
			"(src/skills/decision/SKILL.md) and the decision template (templates/decision.md) say", strings.Join(unexplained, ", "), namedSections(sections))
	case len(stock) > 0:
		return fmt.Sprintf("chapter(s) %s open with a stock phrase such as \"This is one case of\"; open with the current situation in plain technical English, "+
			"as the decision skill's note shape says", strings.Join(stock, ", "))
	case wanted && !any:
		return "no chapter asks for a bless, so the deck asks the person nothing; " + remedy
	}
	return ""
}

func in(list []string, item string) bool { return slices.Contains(list, item) }

// copyTree copies the folder src to dst, leaving out every entry whose name starts with a dot.
func copyTree(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if rel != "." && strings.HasPrefix(info.Name(), ".") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target, info.Mode().Perm())
	})
}

// copyFile writes the file from's bytes to the file to, with mode.
func copyFile(from, to string, mode os.FileMode) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, mode)
}
