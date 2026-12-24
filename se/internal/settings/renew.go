package settings

// This file is cfg/renew (ER1.7): it writes the old keys of se.yaml as SE names them now.

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/msg"
	"se/internal/resolve"
)

// RenewName is the request that renews the old keys of the project.
const RenewName = "cfg/renew"

// useRenew is the remedy of each old key of se.yaml: one command for all of them.
const useRenew = "run se cfg renew: it writes the new key in place of each old one, with its value and its reason"

// renamed gives the entry of the register es that an old key of a level names, or a key of an entry that is fixed, and the
// keys it has now: more than one where a rule of before is several now, and none where the entry is fixed.
func renamed(es []errid.Entry, key string) (e errid.Entry, now []string, ok bool) {
	old, finding := strings.CutPrefix(key, "finding.")
	g, before := strings.CutPrefix(key, "guard.") // the level of a rule that looks before the act, in an older SE
	if before {
		old, finding = g, true
	}
	part := "level"
	if !finding {
		rest, isRule := strings.CutPrefix(key, "rule.")
		i := strings.LastIndex(rest, ".")
		if !isRule || i < 0 {
			return e, nil, false
		}
		old, part = rest[:i], rest[i+1:]
	}
	for _, x := range es {
		if before && !slices.Contains(x.Doors, "command") || finding && !before && x.Level == resolve.LevelBlock { // one that refuses had never the key of a finding
			continue
		}
		if (old == "" || old != x.Was && old != x.Name) && (finding || old != x.ID.String() || x.Fixed == "" && part != "on") {
			continue
		}
		if !ok {
			e, ok = x, true
		}
		if x.Fixed == "" && (part == "level" || part == "on") {
			now = append(now, api.LevelKey(x.ID.String())) // rule.<id>.on of an older SE is the level off
		}
	}
	return e, now, ok
}

// stillCounts gives the keys of now that the old key sets until it is renewed; none for the switch rule.<id>.on, which had other values.
func stillCounts(es []errid.Entry, key string) []string {
	if strings.HasSuffix(key, ".on") {
		return nil
	}
	_, now, _ := renamed(es, key)
	return now
}

// levelNow gives the level v as SE spells it now.
func levelNow(v any) any {
	if s, ok := map[any]string{"warn": "warning", "information": "info", "false": "off", false: "off"}[v]; ok {
		return s
	}
	return v
}

// renew answers cfg/renew: each old key of se.yaml gets its name and its place of now, with its value, its reason and its
// comments. A key that SE cannot name stays, and the answer names it.
func (o *Service) renew(r *msg.Request) (*msg.Answer, error) {
	if r.Actor != "person" || r.Proof == "" {
		return nil, msg.Refuse(errid.SettingsPersonOnly, "only the person changes settings (C39)", "the person renews the keys",
			"type se cfg renew in the shell")
	}
	files := o.files()
	if len(files) == 0 {
		return nil, msg.Refuse(errid.SettingsNoProject, "this folder is no SE project: SE keeps no settings here",
			ProjectFile+" at the top of the project, with the key project:", "se new makes it an SE project")
	}
	if _, probs := parse(ProjectFile, files[0].data); files[0].err != nil || len(probs) > 0 {
		return nil, msg.Refuse(errid.SettingsFileForm, ProjectFile+" does not read as settings", "a settings file in YAML",
			"fix "+ProjectFile+" first; se status W names the line")
	}
	l, err := o.layers(files[:1])
	if err != nil {
		return nil, err
	}
	var done, left []string
	err = o.Files.Update(ProjectFile, ModuleName, func(b []byte) ([]byte, error) {
		var err error
		b, done, left, err = l.renewed(b)
		return b, err
	})
	if err != nil {
		return nil, err
	}
	if err := o.Follow(); err != nil {
		return nil, err
	}
	return &msg.Answer{Text: fmt.Sprintf("renewed %d of %d old keys in %s", len(done), len(done)+len(left), ProjectFile), Lines: append(done, left...)}, nil
}

// Renewed gives the settings file b with each old key as SE names it now, from the manifests built into SE: what se cfg renew
// writes. done says each key that moved with its value, and left each one that a person has to decide. A key that SE does not
// know is not named: it can be one of a component.
func Renewed(b []byte) (out []byte, done, left []string, err error) {
	if _, probs := parse(ProjectFile, b); len(probs) > 0 {
		return b, nil, nil, nil // what does not read is a finding, and nothing moves in it
	}
	o := &Service{Port: noHub{}}
	l, err := o.layers([]file{{path: ProjectFile, data: b}})
	if err != nil {
		return b, nil, nil, err
	}
	if out, done, left, err = l.renewed(b); err != nil {
		return b, nil, nil, err
	}
	return out, done, slices.DeleteFunc(left, func(s string) bool { return strings.HasSuffix(s, noKey) }), nil
}

// noHub is a port on which nobody writes: every value is its default.
type noHub struct{ sio.HubPort }

func (noHub) Read(name string, _ ...string) (sio.Value, error) { return sio.Value{Name: name}, nil }

// noKey ends the line of an old key that has none of now.
const noKey = " stays: SE has no key for it"

// renewed gives the project's settings file b, which the layers were read from, with its old keys renewed. done and left are the
// lines of the keys that moved and of those that stay.
func (l layers) renewed(b []byte) (out []byte, done, left []string, err error) {
	params := map[string]Param{}
	for _, p := range l.params {
		params[p.Key] = p
	}
	set := maps.Clone(l.project)
	doc, top := tree(b)
	for _, key := range slices.Sorted(maps.Keys(l.project)) {
		at := l.project[key].Module
		p, known := params[key]
		if known && placed(p, l.project[key], map[string]bool{at: true}) == nil {
			continue
		}
		names, module := []string{key}, p.Module
		if !known {
			_, names, _ = renamed(l.es, key)
			module = ""
		} else if p.Core {
			module = ""
		}
		if len(names) == 0 {
			left = append(left, key+noKey)
			continue
		}
		if strings.HasSuffix(key, ".on") { // the switch of a rule of an older SE: on says nothing more, and off held over the level
			if l.project[key].Value == true {
				if at != "" {
					key = "components.se.config." + at + "." + key
				}
				take(top, key)
				done = append(done, key+" is gone: a rule is on until its level is off")
				continue
			}
			for _, now := range names {
				take(top, now)
				delete(set, now)
			}
		}
		if i := slices.IndexFunc(names, func(now string) bool { _, twice := set[now]; return now != key && twice }); i >= 0 {
			left = append(left, key+" stays: "+names[i]+" is set too; keep one of the two")
			continue
		}
		value := move(&b, top, at, key, module, names[0])
		for _, now := range names[1:] { // several rules of now had this one key
			m, _, i := lookup(top, names[0])
			mm, rest, _ := lookup(top, now)
			mm.Content = append(mm.Content, scalarNode(rest), m.Content[i+1])
		}
		for i, now := range names {
			set[now], names[i] = l.project[key], where(module, now)
		}
		done = append(done, fmt.Sprintf("%s is %s now, with the value %s", key, strings.Join(names, " and "), value))
	}
	if len(done) == 0 {
		return b, nil, left, nil
	}
	if out, err = keep.YAML(b, doc); err != nil {
		return nil, nil, nil, unkept(ProjectFile, err)
	}
	return out, done, left, nil
}

// where gives the place of the key of module in se.yaml.
func where(module, key string) string {
	if module == "" {
		return key
	}
	return "components.se.config." + module + ": " + key
}

// move moves the setting key of the module at to the module to under the name now, and gives its value; "" is the top of the file. The
// comments above the key and beside the value go with it: they leave their lines in b, the text of the file.
func move(b *[]byte, top *yaml.Node, at, key, to, now string) string {
	from := top
	if at != "" {
		from = child(top, "components", "se", "config", at)
	}
	m, _, i := lookup(from, key)
	if i < 0 {
		return ""
	}
	k, v := m.Content[i], m.Content[i+1]
	if at == to { // the old key keeps its line
		if mm, rest, _ := lookup(from, now); mm == m {
			k.Value = rest
			return spell(now, v)
		}
	}
	take(from, key)
	target := top
	if to != "" {
		target = child(top, "components", "se", "config", to)
	} else if at != "" && len(from.Content) == 0 {
		take(top, "components.se.config."+at)
	}
	mm, rest, _ := lookup(target, now)
	k.Value = rest
	mm.Content = append(mm.Content, k, v)
	*b = untold(*b, k, v)
	return spell(now, v)
}

// untold takes the comments above the key k and beside its value v out of b, the text that they were read from, and makes both new to the
// text, so that keep.YAML writes them with their comments. The lines stay, for the other nodes count them. A comment with an
// empty line below it is of no key, and stays.
func untold(b []byte, k, v *yaml.Node) []byte {
	lines := bytes.SplitAfter(b, []byte("\n"))
	bare := func(l []byte) []byte { return bytes.TrimRight(l, "\r\n") }
	if c := v.LineComment; c != "" {
		l := lines[v.Line-1]
		if text, ok := bytes.CutSuffix(bare(l), []byte(c)); ok {
			lines[v.Line-1], v.Line = slices.Concat(bytes.TrimRight(text, " \t"), l[len(bare(l)):]), 0
		}
	}
	// The library gives a comment above a key with the line ends of Windows to the key before, so the text itself says it.
	at := k.Line - 1
	in := len(lines[at]) - len(bytes.TrimLeft(lines[at], " "))
	k.HeadComment = ""
	for i := at - 1; i >= 0 && len(lines[i]) > in && lines[i][in] == '#' && len(bytes.TrimLeft(lines[i][:in], " ")) == 0; i-- {
		k.HeadComment = strings.TrimRight(string(bare(lines[i]))[in:]+"\n"+k.HeadComment, "\n")
		lines[i], k.Line = lines[i][len(bare(lines[i])):], 0
	}
	return bytes.Join(lines, nil)
}

// spell writes the value v of key as SE spells the level of a rule now, and gives it.
func spell(key string, v *yaml.Node) string {
	v = plain(v)
	if now := levelNow(v.Value); now != any(v.Value) && strings.HasPrefix(key, "rule.") && strings.HasSuffix(key, ".level") {
		v.Value, v.Tag = now.(string), "!!str"
	}
	return v.Value
}

// plain gives the value alone of a value with its reason.
func plain(v *yaml.Node) *yaml.Node {
	if j := index(v, "value"); j >= 0 {
		return v.Content[j+1]
	}
	return v
}

// take takes key out of the map m, and each map that holds nothing more with it.
func take(m *yaml.Node, key string) bool {
	if i := index(m, key); i >= 0 {
		m.Content = slices.Delete(m.Content, i, i+2)
		return true
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		rest, ok := strings.CutPrefix(key, m.Content[i].Value+".")
		if v := m.Content[i+1]; ok && v.Kind == yaml.MappingNode && index(v, "value") < 0 && take(v, rest) {
			if len(v.Content) == 0 {
				m.Content = slices.Delete(m.Content, i, i+2)
			}
			return true
		}
	}
	return false
}
