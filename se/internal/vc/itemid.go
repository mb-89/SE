package vc

import (
	"errors"
	"iter"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/msg"
)

// Ledger is the file of the IDs that se id gave on this machine (VC2.6 I5): one ID per line, machine-local. The rule
// chk-026 finds an item ID of a known prefix that it does not hold.
const Ledger = ".se/ids.local"

// SettingsFile is the project's settings; its keys ids.prefixes.<P> hold the project's own prefixes (U6).
const SettingsFile = "se.yaml"

// PrefixKeys starts the keys of the project's own prefixes in se.yaml: ids.prefixes.<P>.
const PrefixKeys = "ids.prefixes."

// Prefixes gives SE's own prefixes and what each names (U6). A project adds its own in se.yaml.
func Prefixes() map[string]string {
	return map[string]string{
		"REQ": "requirement", "DI": "design input", "DO": "design output", "RSK": "risk", "D": "decision",
		"N": "note",
	}
}

// Taken gives the IDs of the ledger; nil when there is no ledger.
func Taken(f sio.Files) (map[string]bool, error) {
	b, err := f.Read(Ledger)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, msg.Refuse(errid.VcIdLedger, "the ledger "+Ledger+" cannot be read: "+msg.First(err.Error()), "it holds the IDs that se id gave on this machine",
			"check the folder .se of the project")
	}
	out := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			out[NormalID(l)] = true
		}
	}
	return out, nil
}

// NormalID gives id in its one written form: upper case, with I and L read as 1 and O as 0 in the body (U1).
func NormalID(id string) string {
	prefix, body, _ := strings.Cut(strings.ToUpper(strings.TrimSpace(id)), "-")
	if body == "" {
		return strings.ToUpper(strings.TrimSpace(id))
	}
	return prefix + "-" + strings.NewReplacer("I", "1", "L", "1", "O", "0").Replace(body)
}

var (
	prefixForm = regexp.MustCompile(`^[A-Z]{1,4}$`)
	// givenForm is an ID as se id gives it. Its body has no U, and a person can write an I, an L or an O in it (U1).
	givenForm = regexp.MustCompile(`^([A-Z]{1,4})-([0-9A-TV-Za-tv-z]+)$`)
	numbered  = regexp.MustCompile(`^` + IDText + `$`)
)

// PrefixForm says whether p can be the prefix of an ID: 1 to 4 letters in upper case.
func PrefixForm(p string) bool { return prefixForm.MatchString(p) }

// ProjectPrefixes gives SE's prefixes and the project's own from se.yaml (ids.prefixes.<P>, dotted or nested).
func ProjectPrefixes(f sio.Files) (map[string]string, error) {
	out := Prefixes()
	b, err := f.Read(SettingsFile)
	if errors.Is(err, sio.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return nil, msg.Refuse(errid.SettingsFileUnreadable, SettingsFile+" cannot be read: "+msg.First(err.Error()), "the project's prefixes are in "+SettingsFile,
			"check "+SettingsFile)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, msg.Refuse(errid.SettingsFileForm, SettingsFile+" is no YAML: "+msg.First(err.Error()), "the project's prefixes are in "+SettingsFile,
			"fix "+SettingsFile)
	}
	var add func(at string, v any)
	add = func(at string, v any) {
		if m, ok := v.(map[string]any); ok {
			for k, x := range m {
				add(at+"."+k, x)
			}
		} else if p, ok := strings.CutPrefix(at, "."+PrefixKeys); ok && PrefixForm(strings.ToUpper(p)) {
			out[strings.ToUpper(p)], _ = v.(string)
		}
	}
	add("", doc)
	return out, nil
}

// NameID gives the ID a file's name holds ("docs/decisions/D-7K3MQ.md" holds D-7K3MQ), or "".
func NameID(p string) string {
	if base := strings.TrimSuffix(path.Base(p), path.Ext(p)); givenForm.MatchString(base) {
		return NormalID(base)
	}
	return ""
}

// IDText is the form of the ID of a requirement.
const IDText = `[A-Z][A-Za-z]*(?:[-_][A-Z]+)*[-_]?\d+(?:[.-]\d+)*(?:\.?[a-z])?`

// ItemID gives the id of the item that a Markdown file is, by its front matter, or "". A page of a docs site has an id
// too, its address there (intro, 1_simple_cli): it names an item only when it has the form of an item's ID or is in
// capitals, or when the page says what the item is.
func ItemID(b []byte) string {
	id := ""
	said := false
	for k, v := range FrontKeys(b) {
		switch k {
		case "id":
			id = v
		case "kind", "template", "state", "traces", "serves":
			said = true
		}
	}
	if said || ItemForm(id) || id != "" && id[0] >= 'A' && id[0] <= 'Z' && id == strings.ToUpper(id) {
		return id
	}
	return ""
}

// ItemForm says whether id has the form of an item's ID, which no word of a text has: that of a requirement (R1), or a
// prefix with a body from the ID service (REQ-7K3MQ), in lower case only with a prefix of SE.
func ItemForm(id string) bool {
	up := strings.ToUpper(id)
	prefix, body, _ := strings.Cut(up, "-")
	return numbered.MatchString(id) || len(body) >= 5 && NameID(up) != "" && (id == up || Prefixes()[prefix] != "")
}

// SitePage says whether the Markdown file is a page of a docs site: its front matter says how the site shows it, and
// it is no item.
func SitePage(b []byte) bool {
	if ItemID(b) != "" {
		return false
	}
	for k := range FrontKeys(b) {
		switch k {
		case "id", "title", "authors", "slug", "layout", "permalink", "sidebar_label", "sidebar_position", "hide_title", "nav_order":
			return true
		}
	}
	return false
}

// FrontKeys gives each top-level key of a Markdown file's front matter with its value, and each key of se:, where a
// document from a template of SE has its own. Any other indented one is of something in the page. None for a file with no
// front matter.
func FrontKeys(b []byte) iter.Seq2[string, string] {
	return func(yield func(k, v string) bool) {
		f, ok := keep.Cut(b)
		if !ok {
			return
		}
		own := false // in se:
		for _, l := range strings.Split(keep.LF(f.Head), "\n") {
			if !strings.HasPrefix(l, " ") {
				own = strings.TrimRight(l, " ") == "se:"
			} else if own {
				l = strings.TrimLeft(l, " ")
			}
			if k, v, ok := strings.Cut(l, ":"); ok && !yield(strings.TrimRight(k, " "), strings.Trim(strings.TrimSpace(v), `"'`)) {
				return
			}
		}
	}
}

// TakenPrefix says whether id has the form of an ID that se id gives, of a prefix SE or the project knows.
func TakenPrefix(f sio.Files, id string) (bool, error) {
	m := givenForm.FindStringSubmatch(NormalID(id))
	if m == nil || len(m[2]) < 5 {
		return false, nil
	}
	known, err := ProjectPrefixes(f)
	_, ok := known[m[1]]
	return ok, err
}
