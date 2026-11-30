package delegation

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"se/components/template"
)

// message write: the text of an interface template from its fields, checked against the schema
// generated beside SE's scripts (scripts/interfaces/<name>.json), as scripts/interfaces.py `write`
// writes and checks it; that module's docstring owns the format. A session prompt's `se` field
// defaults to SE's root.

func init() { startHandlers["message write"] = runMessageWrite }

// seRootField is the field a session prompt names its SE checkout's root by.
const seRootField = "se"

// cloudSERoot is the SE root of a cloud session, where its plugin is installed: a prompt for a
// session on a branch (`place` `branch`, the work model's Without gh) names it, not the writer's.
const cloudSERoot = "~/.claude/skills/se"

var placeholder = regexp.MustCompile(`\{([a-z_][a-z0-9_]*)\}`)

// generatedInterface is interface template name's generated file in SE's checkout se.
func generatedInterface(se, name string) (*Obj, error) {
	path := filepath.Join(se, "scripts", "interfaces") + string(filepath.Separator) + name + ".json" // as Python joins it, a name's ".." kept
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, refuse("interfaces: no generated schema for %s at %s (%s); run `uv run python scripts/templates.py interfaces`", name, path, pyOSError(err, path))
	}
	v, err := Loads(string(data))
	if err != nil {
		return nil, refuse("interfaces: no generated schema for %s at %s (%v); run `uv run python scripts/templates.py interfaces`", name, path, err)
	}
	o, ok := v.(*Obj)
	if !ok {
		return nil, refuse("interfaces: %s holds no schema; run `uv run python scripts/templates.py interfaces`", path)
	}
	if _, ok := o.Get("schema").(*Obj); !ok {
		return nil, refuse("interfaces: %s holds no schema; run `uv run python scripts/templates.py interfaces`", path)
	}
	return o, nil
}

// isFloat is whether a JSON number reads as Python's float.
func isFloat(n json.Number) bool { return strings.ContainsAny(string(n), ".eE") }

// pyFloat is Python's repr of a float.
func pyFloat(f float64) string {
	switch {
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	case math.IsNaN(f):
		return "nan"
	}
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mantissa, exp, _ := strings.Cut(e, "e")
	n, _ := strconv.Atoi(exp)
	if n >= -4 && n < 16 {
		s := strconv.FormatFloat(f, 'f', -1, 64)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return s
	}
	sign := "+"
	if n < 0 {
		sign, n = "-", -n
	}
	return fmt.Sprintf("%se%s%02d", mantissa, sign, n)
}

// pyStr is Python's str of a JSON value; nested values are their repr.
func pyStr(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case nil:
		return "None"
	}
	return pyReprValue(v)
}

// pyReprValue is Python's repr of a JSON value.
func pyReprValue(v any) string {
	switch v := v.(type) {
	case nil:
		return "None"
	case string:
		return template.ReprString(v)
	case bool:
		if v {
			return "True"
		}
		return "False"
	case json.Number:
		if isFloat(v) {
			f, _ := v.Float64()
			return pyFloat(f)
		}
		return v.String()
	case int:
		return strconv.Itoa(v)
	case []any:
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = pyReprValue(x)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *Obj:
		var parts []string
		for _, k := range v.Keys() {
			parts = append(parts, template.ReprString(k)+": "+pyReprValue(v.Get(k)))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return fmt.Sprint(v)
}

// pyTypeName is Python's name of a JSON value's type.
func pyTypeName(v any) string {
	switch v := v.(type) {
	case nil:
		return "NoneType"
	case string:
		return "str"
	case bool:
		return "bool"
	case json.Number:
		if isFloat(v) {
			return "float"
		}
		return "int"
	case int:
		return "int"
	case []any:
		return "list"
	case *Obj:
		return "dict"
	}
	return fmt.Sprintf("%T", v)
}

// pySpace is whether Python's str.split splits at r.
func pySpace(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\v', '\f', '\r', 0x1c, 0x1d, 0x1e, 0x1f, 0x85, 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// empty is whether a value is one of Python's (None, "", []).
func empty(v any) bool {
	switch v := v.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case []any:
		return len(v) == 0
	}
	return false
}

// messageLine is message with each field's value, its whitespace runs one space (interfaces.py
// `line`).
func messageLine(message string, values *Obj) string {
	return placeholder.ReplaceAllStringFunc(message, func(match string) string {
		name := match[1 : len(match)-1]
		value := ""
		if values.Has(name) {
			value = pyStr(values.Get(name))
		}
		return strings.Join(strings.FieldsFunc(value, pySpace), " ")
	})
}

// messageText is a snippet with each field's value: a rows field's line one line per row, a case
// field its case's line, every other field as messageLine writes it (interfaces.py `text`).
func messageText(message string, values, rows, cases *Obj) string {
	var out []string
	for _, line := range strings.Split(message, "\n") {
		trimmed := strings.TrimFunc(line, pySpace)
		if m := placeholder.FindStringSubmatch(trimmed); m != nil && m[0] == trimmed && rows.Has(m[1]) {
			list, _ := values.Get(m[1]).([]any)
			for _, row := range list {
				if o, ok := row.(*Obj); ok {
					out = append(out, messageLine(Str(rows.Get(m[1])), o))
				}
			}
			continue
		}
		for _, name := range cases.Keys() {
			if strings.Contains(line, "{"+name+"}") {
				chosen, _ := cases.Get(name).(*Obj)
				text := ""
				if chosen != nil && chosen.Has(pyStr(values.Get(name))) {
					text = Str(chosen.Get(pyStr(values.Get(name))))
				}
				line = strings.ReplaceAll(line, "{"+name+"}", text)
			}
		}
		out = append(out, messageLine(line, values))
	}
	return strings.Join(out, "\n")
}

// typeProblem is what is wrong with one value against its property, "" where nothing is.
func typeProblem(key string, shape *Obj, value any) string {
	switch Str(shape.Get("type")) {
	case "string":
		text, ok := value.(string)
		if !ok {
			return key + " is " + pyTypeName(value) + "; the schema takes a string"
		}
		if enum, has := shape.Get("enum").([]any); has || shape.Has("enum") {
			for _, e := range enum {
				if e == text {
					return ""
				}
			}
			names := make([]string, len(enum))
			for i, e := range enum {
				names[i] = pyStr(e)
			}
			return key + " is " + template.ReprString(text) + "; one of " + strings.Join(names, ", ")
		}
	case "array":
		list, ok := value.([]any)
		if !ok {
			return key + " is " + pyTypeName(value) + "; the schema takes a list"
		}
		item, _ := shape.Get("items").(*Obj)
		if item == nil {
			item = O()
		}
		for i, entry := range list {
			if problem := typeProblem(fmt.Sprintf("%s item %d", key, i+1), item, entry); problem != "" {
				return problem
			}
		}
	case "object":
		o, ok := value.(*Obj)
		if !ok {
			return key + " is " + pyTypeName(value) + "; the schema takes a mapping"
		}
		if shape.Has("properties") {
			if inner := schemaProblems(shape, o); len(inner) > 0 {
				return key + ": " + strings.Join(inner, "; ")
			}
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return key + " is " + pyTypeName(value) + "; the schema takes true or false"
		}
	}
	return ""
}

// schemaProblems is what the generated schema (an object of named properties) refuses in values.
func schemaProblems(schema, values *Obj) []string {
	properties, _ := schema.Get("properties").(*Obj)
	if properties == nil {
		properties = O()
	}
	var found []string
	required, _ := schema.Get("required").([]any)
	for _, key := range required {
		name := Str(key)
		if empty(values.Get(name)) {
			found = append(found, name+" is required")
		}
	}
	if additional, ok := schema.Get("additionalProperties").(bool); ok && !additional {
		for _, key := range values.Keys() {
			if !properties.Has(key) {
				found = append(found, key+" is no field of the schema; its fields are "+strings.Join(properties.Keys(), ", "))
			}
		}
	}
	for _, key := range values.Keys() {
		if !properties.Has(key) || empty(values.Get(key)) {
			continue
		}
		shape, _ := properties.Get(key).(*Obj)
		if shape == nil {
			shape = O()
		}
		if problem := typeProblem(key, shape, values.Get(key)); problem != "" {
			found = append(found, problem)
		}
	}
	return found
}

// writeMessage is interface template name's text with values, checked against its generated
// schema (interfaces.py `write`).
func writeMessage(data *Obj, name string, values *Obj) (string, error) {
	message := Str(data.Get("message"))
	if message == "" {
		return "", refuse("interfaces: %s is no message; its template declares no message line", name)
	}
	if found := schemaProblems(data.Get("schema").(*Obj), values); len(found) > 0 {
		return "", refuse("interfaces: the %s message (%s %s) refuses: %s", name, pyStr(data.Get("template")), pyStr(data.Get("version")), strings.Join(found, "; "))
	}
	if strings.Contains(message, "\n") {
		rows, _ := data.Get("rows").(*Obj)
		cases, _ := data.Get("cases").(*Obj)
		if rows == nil {
			rows = O()
		}
		if cases == nil {
			cases = O()
		}
		return messageText(message, values, rows, cases), nil
	}
	return messageLine(message, values), nil
}

func runMessageWrite(_ context.Context, env Env, a Args) (int, error) {
	text := a.Str("fields-json")
	if !a.Given("fields-json") {
		var err error
		if text, err = readFile(a.Str("fields"), "fields"); err != nil {
			return 0, err
		}
	}
	v, err := Loads(text)
	if err != nil {
		return 0, refuse("message write: the fields are no JSON (%v)", err)
	}
	values, ok := v.(*Obj)
	if !ok {
		return 0, refuse("message write: the fields are one JSON object, a field's name to its value")
	}
	name := a.Pos("template")
	data, err := generatedInterface(env.SE, name)
	if err != nil {
		return 0, err
	}
	properties, _ := data.Get("schema").(*Obj).Get("properties").(*Obj)
	if properties != nil && properties.Has(seRootField) && !truthy(values.Get(seRootField)) {
		root := filepath.ToSlash(env.SE)
		if place, ok := values.Get("place").(string); ok && place == "branch" {
			root = cloudSERoot // a session on a branch is a cloud session, SE installed as its plugin
		}
		values = values.Copy().Set(seRootField, root)
	}
	written, err := writeMessage(data, name, values)
	if err != nil {
		return 0, refuse("%v: fill every field it names and write it again", err)
	}
	fmt.Fprintln(env.Stdout, written)
	return 0, nil
}
