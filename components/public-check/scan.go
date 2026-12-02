package publiccheck

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Hit is one finding: where, its label and what its line adds.
type Hit struct {
	Location, Label, Detail string
}

func (h Hit) String() string { return h.Location + ": " + h.Label + h.Detail }

// Report is what a check found.
type Report struct {
	Hits      []Hit
	Warnings  []string
	Digests   []string
	Files     int
	Commits   int
	AllowUsed int
	Off       []string
}

func isBinary(data []byte) bool { return bytes.IndexByte(data, 0) >= 0 }

// decode reads a file as the check reads it: UTF-8, else Latin-1; a binary file with its NUL bytes
// dropped (keeping its newlines countable and exposing UTF-16 text), as Latin-1.
func decode(data []byte) string {
	if isBinary(data) {
		data = bytes.ReplaceAll(data, []byte{0}, nil)
		return latin1(data)
	}
	if utf8.Valid(data) {
		return string(data)
	}
	return latin1(data)
}

func latin1(data []byte) string {
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b)
	}
	return string(runes)
}

func isLocalTerm(label string) bool { return strings.HasPrefix(label, "local-term:") }

// scanFiles adds the hits in tracked files that no entry of allow covers. With digests, each
// public-label content hit's digest is printed, and an uncovered one's hit ends with it; a
// local-term hit never gets one. A blob clean knows clean is not matched, and one without a
// content match is added to it.
func scanFiles(files []File, patterns []Pattern, allow []*AllowEntry, report *Report, digests bool, clean *cleanStore) {
	covering := func(path, shown string, line int, label, value string) []*AllowEntry {
		var found []*AllowEntry
		for _, entry := range allow {
			if entry.matches(path, line, label, value) {
				found = append(found, entry)
			}
		}
		for _, entry := range found {
			entry.used = true
			if entry.Label == "" && entry.Commit == "" {
				entry.public = entry.public || !isLocalTerm(label)
				entry.covered = append(entry.covered, shown+" "+label)
			}
		}
		return found
	}
	for _, file := range files {
		report.Files++
		shown := Redact(file.Path, patterns)
		for _, label := range foundLabels(file.Path, patterns) {
			if len(covering(file.Path, shown, 0, label, "")) == 0 {
				report.Hits = append(report.Hits, Hit{Location: shown + " (file name)", Label: label})
			}
		}
		if clean.clean(file.Sha) {
			continue
		}
		binary := ""
		if isBinary(file.Data) {
			binary = " (binary)"
		}
		type pending struct {
			hit   Hit
			value string
		}
		var uncovered []pending
		matches := Matches(decode(file.Data), patterns)
		if len(matches) == 0 {
			clean.add(file.Sha)
		}
		for _, m := range matches {
			value := ""
			if !isLocalTerm(m.Label) {
				value = Digest(m.Text)
			}
			place := fmt.Sprintf("%s:%d:%d", shown, m.Line, m.Column)
			found := covering(file.Path, shown, m.Line, m.Label, value)
			if digests && value != "" {
				var named []string
				for _, entry := range found {
					named = append(named, entry.where())
				}
				line := fmt.Sprintf("digest %s %s sha256:%s", place, m.Label, value)
				if len(named) > 0 {
					line += " (" + strings.Join(named, ", ") + ")"
				}
				report.Digests = append(report.Digests, line)
			}
			if len(found) == 0 {
				uncovered = append(uncovered, pending{Hit{Location: place + binary, Label: m.Label}, value})
			}
		}
		var moved []*AllowEntry
		for _, entry := range allow {
			if entry.Path == file.Path && entry.PathLine != 0 && !entry.used {
				moved = append(moved, entry)
			}
		}
		for _, p := range uncovered {
			p.hit.Detail = movedEntries(moved, shown, p.hit.Label)
			if digests && p.value != "" {
				p.hit.Detail += " sha256:" + p.value
			}
			report.Hits = append(report.Hits, p.hit)
		}
	}
}

// foundLabels is the label of every accepted match in text, in the order of their places, as
// Python's find walks them (one per place and label).
func foundLabels(text string, patterns []Pattern) []string {
	var labels []string
	for _, m := range Matches(text, patterns) {
		labels = append(labels, m.Label)
	}
	return labels
}

// movedEntries is the end of a content hit no entry covers, in a file whose unused path:line
// entries are moved: each names itself, then how to key the hit by its text.
func movedEntries(moved []*AllowEntry, shown, label string) string {
	if len(moved) == 0 {
		return ""
	}
	var named strings.Builder
	for _, entry := range moved {
		fmt.Fprintf(&named, "; %s names %s:%d and covers no hit", entry.where(), shown, entry.PathLine)
	}
	key := "key it by its text ('" + digestForm + "', which --digests prints)"
	if isLocalTerm(label) {
		key = "key it in " + LocalFile + " by its term's line ('" + localAllowForm + "  # reason')"
	}
	return named.String() + ": if it was for this one, its line moved; " + key
}

// obs's data island, as obs's artifact_data.py finds it: the first script element whose opening tag
// starts `<script id="artifact-data"`, its body up to the first closing tag.
var islandOpening = regexp.MustCompile(`<script id="artifact-data"[^>]*>`)

const (
	islandClosing = "</script>"
	island        = "artifact-data"
)

// attributes is the attributes of one opening tag, as HTML reads them: names lower case, values
// unquoted, a bare name valued "" (Python's html.parser gives it None, which no check compares).
var attribute = regexp.MustCompile(`([^\s"'>/=]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?`)

func attributes(tag string) map[string]*string {
	attrs := map[string]*string{}
	inner := strings.TrimSuffix(strings.TrimPrefix(tag, "<script"), ">")
	for _, m := range attribute.FindAllStringSubmatch(inner, -1) {
		name := strings.ToLower(m[1])
		var value *string
		for _, v := range m[2:] {
			if v != "" {
				text := v
				value = &text
			}
		}
		if value == nil && strings.Contains(m[0], "=") {
			empty := ""
			value = &empty
		}
		attrs[name] = value
	}
	return attrs
}

func repr(value *string) string {
	if value == nil {
		return "None"
	}
	return "'" + *value + "'"
}

// islandText is the JSON text of the page's data island, found false where it has none; one that
// is neither plain JSON nor base64 gzip of UTF-8 JSON is a setup error naming the file and why.
func islandText(where, text string) (string, bool, error) {
	opening := islandOpening.FindStringIndex(text)
	if opening == nil {
		return "", false, nil
	}
	end := strings.Index(text[opening[1]:], islandClosing)
	if end < 0 {
		return "", false, setup("%s: its %s island has no closing </script>", where, island)
	}
	body := text[opening[1] : opening[1]+end]
	attrs := attributes(text[opening[0]:opening[1]])
	kind, encoding := attrs["type"], attrs["data-encoding"]
	if encoding != nil && *encoding == "gzip" {
		if kind == nil || *kind != "application/octet-stream" {
			return "", false, setup("%s: its %s island is gzip of type %s, not application/octet-stream", where, island, repr(kind))
		}
		raw, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(body), ""))
		if err == nil {
			var reader *gzip.Reader
			if reader, err = gzip.NewReader(bytes.NewReader(raw)); err == nil {
				var data []byte
				if data, err = io.ReadAll(reader); err == nil {
					if !utf8.Valid(data) {
						err = fmt.Errorf("its text is no UTF-8")
					} else {
						return string(data), true, nil
					}
				}
			}
		}
		return "", false, setup("%s: its %s island is no base64 gzip of UTF-8 text (%v)", where, island, err)
	}
	if encoding == nil && kind != nil && *kind == "application/json" {
		return body, true, nil
	}
	return "", false, setup("%s: its %s island has data-encoding %s and type %s, neither gzip nor plain JSON",
		where, island, repr(encoding), repr(kind))
}

// islandString is one key or string value of the island with its field path, named as obs's
// exposure.py names them: `artifact-data notes[0].html`, a key's path followed by ` (the key)`.
type islandString struct{ where, text string }

func islandStrings(value any, where string, out *[]islandString) {
	switch v := value.(type) {
	case string:
		*out = append(*out, islandString{strings.TrimRight(where, " "), v})
	case *ordered:
		for _, pair := range v.pairs {
			sep := "."
			if strings.HasSuffix(where, " ") {
				sep = ""
			}
			path := where + sep + pair.key
			*out = append(*out, islandString{path + " (the key)", pair.key})
			islandStrings(pair.value, path, out)
		}
	case []any:
		for i, item := range v {
			islandStrings(item, fmt.Sprintf("%s[%d]", strings.TrimRight(where, " "), i), out)
		}
	}
}

// ordered is a JSON object with its keys in their order, as Python's json.loads keeps them; a key
// given twice keeps its last value at its first place.
type ordered struct {
	pairs []struct {
		key   string
		value any
	}
}

func parseJSON(text string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	value, err := parseValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("extra data after the value")
	}
	return value, nil
}

func parseValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch t := token.(type) {
	case json.Delim:
		switch t {
		case '{':
			object := &ordered{}
			index := map[string]int{}
			for decoder.More() {
				key, err := decoder.Token()
				if err != nil {
					return nil, err
				}
				value, err := parseValue(decoder)
				if err != nil {
					return nil, err
				}
				name := key.(string)
				if i, ok := index[name]; ok {
					object.pairs[i].value = value
					continue
				}
				index[name] = len(object.pairs)
				object.pairs = append(object.pairs, struct {
					key   string
					value any
				}{name, value})
			}
			_, err := decoder.Token()
			return object, err
		case '[':
			list := []any{}
			for decoder.More() {
				value, err := parseValue(decoder)
				if err != nil {
					return nil, err
				}
				list = append(list, value)
			}
			_, err := decoder.Token()
			return list, err
		}
	}
	return token, nil
}

// BuiltFiles is the built file at path, named by its file name, or every regular file under the
// folder path, recursively, named and sorted by their paths relative to it.
func BuiltFiles(path string) ([]File, error) {
	info, err := os.Stat(path)
	if err == nil && info.Mode().IsRegular() {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, setup("--built %s: %v", path, err)
		}
		return []File{{Path: filepath.Base(path), Data: data}}, nil
	}
	if err != nil || !info.IsDir() {
		return nil, setup("--built %s: no such file or folder", path)
	}
	var files []File
	walk := filepath.WalkDir(path, func(item string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if info, err := os.Stat(item); err != nil || !info.Mode().IsRegular() {
			return nil
		}
		rel, _ := filepath.Rel(path, item)
		data, err := os.ReadFile(item)
		if err != nil {
			return err
		}
		files = append(files, File{Path: filepath.ToSlash(rel), Data: data})
		return nil
	})
	if walk != nil {
		return nil, setup("--built %s: %v", path, walk)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	if len(files) == 0 {
		return nil, setup("--built %s: the folder holds no file, so nothing would be checked", path)
	}
	return files, nil
}

// scanBuilt adds the hits in built files: each path and raw line as a tracked file's, then its
// decoded island.
func scanBuilt(files []File, patterns []Pattern, report *Report) error {
	for _, file := range files {
		report.Files++
		shown := "built:" + Redact(file.Path, patterns)
		for _, label := range foundLabels(file.Path, patterns) {
			report.Hits = append(report.Hits, Hit{Location: shown + " (file name)", Label: label})
		}
		binary := ""
		if isBinary(file.Data) {
			binary = " (binary)"
		}
		text := decode(file.Data)
		for _, m := range Matches(text, patterns) {
			report.Hits = append(report.Hits, Hit{Location: fmt.Sprintf("%s:%d:%d%s", shown, m.Line, m.Column, binary), Label: m.Label})
		}
		text, found, err := islandText(shown, text)
		if err != nil {
			return err
		}
		if !found {
			continue
		}
		value, err := parseJSON(text)
		if err != nil {
			return setup("%s: its %s island is not JSON (%v)", shown, island, err)
		}
		var strs []islandString
		islandStrings(value, island+" ", &strs)
		for _, s := range strs {
			for _, label := range Labels(s.text, patterns) {
				report.Hits = append(report.Hits, Hit{Location: shown + " " + Redact(s.where, patterns), Label: label})
			}
		}
	}
	return nil
}

// scanMessage adds the hits in a commit message; with a remedy, tracker references, attribution
// trailers and e-mail addresses too (the commit gates).
func scanMessage(where, message string, patterns []Pattern, report *Report, remedy string) {
	for _, m := range Matches(message, patterns) {
		report.Hits = append(report.Hits, Hit{Location: fmt.Sprintf("%s message:%d", where, m.Line), Label: m.Label})
	}
	if remedy == "" {
		return
	}
	for _, r := range TrackerReferences(message) {
		shown := Redact(r.Text, patterns) // a URL may name a private host
		report.Hits = append(report.Hits, Hit{fmt.Sprintf("%s message:%d", where, r.Line), "tracker-reference",
			fmt.Sprintf(" '%s' (%s); %s", shown, trackerRule, remedy)})
	}
	for _, r := range AttributionTrailers(message) {
		source := ""
		if strings.ToLower(r.Text) == "co-authored-by" {
			source = "; " + coAuthorSource
		}
		report.Hits = append(report.Hits, Hit{fmt.Sprintf("%s message:%d", where, r.Line), "attribution-trailer",
			fmt.Sprintf(" '%s:' (%s); %s%s", r.Text, attributionRule, remedy, source)})
	}
	for _, line := range MessageAddresses(message) { // the address may name a person: never shown
		report.Hits = append(report.Hits, Hit{fmt.Sprintf("%s message:%d", where, line), "message-address",
			fmt.Sprintf(" (%s); %s", addressRule, remedy)})
	}
}

func scanIdentity(where, role, identity string, patterns []Pattern, report *Report) {
	for _, label := range Labels(identity, patterns) {
		report.Hits = append(report.Hits, Hit{Location: where + " " + role, Label: label})
	}
}

func scanProjectIdentity(where, role, identity, expected string, patterns []Pattern, report *Report, strict bool) {
	if identity != expected && (strict || !(role == "committer" && identity == WebFlow)) {
		shown := Redact(identity, patterns) // a foreign identity may name a person
		report.Hits = append(report.Hits, Hit{where + " " + role, "foreign-identity",
			fmt.Sprintf(" '%s' is not the project identity '%s'; %s", shown, expected, reidentifyBeforePush)})
	}
}

// scanHistory adds the hits in the identities and messages of revisions; a gate (commits not yet
// pushed) also refuses tracker references, attribution trailers, e-mail addresses in messages and
// identities other than the project identity (GitHub's own too where the identity is strict). A
// commit entry of allow drops the hits of its role (an identity, or the message) on its commit;
// in a gate, where every hit it may cover is looked for, one that drops none is reported unused.
func scanHistory(root string, repo Repo, revisions []string, patterns []Pattern, report *Report, gate bool, allow []*AllowEntry) error {
	expected, strict, owner := "", false, ""
	if gate {
		var err error
		if expected, err = ProjectIdentity(root, repo); err != nil {
			return err
		}
		if expected != "" {
			if strict, err = Strict(root); err != nil {
				return err
			}
			if !strict {
				owner = Owner(repo)
			}
		}
	}
	commits, err := repo.Log(revisions)
	if err != nil {
		return err
	}
	remedy := ""
	if gate {
		remedy = rewordBeforePush
	}
	for _, c := range commits {
		where := "commit " + c.Sha[:min(12, len(c.Sha))]
		report.Commits++
		found := len(report.Hits)
		scanIdentity(where, "author", c.Author, patterns, report)
		if c.Committer != c.Author {
			scanIdentity(where, "committer", c.Committer, patterns, report)
		}
		if expected != "" && (strict || !MadeOnGitHubByOwner(c.Author, c.Committer, owner)) {
			scanProjectIdentity(where, "author", c.Author, expected, patterns, report, strict)
		}
		if expected != "" {
			scanProjectIdentity(where, "committer", c.Committer, expected, patterns, report, strict)
		}
		scanMessage(where, c.Message, patterns, report, remedy)
		entries := map[string]*AllowEntry{}
		for _, entry := range allow {
			if entry.Commit == c.Sha {
				entries[entry.Role] = entry
			}
		}
		kept := report.Hits[:found:found]
		for _, hit := range report.Hits[found:] {
			rest := hit.Location[len(where)+1:]
			role, _, _ := strings.Cut(rest, ":")
			if entry, ok := entries[role]; ok {
				entry.used = true
			} else {
				kept = append(kept, hit)
			}
		}
		report.Hits = kept
		if gate {
			for _, entry := range entries {
				entry.seen = true
			}
		}
	}
	return nil
}
