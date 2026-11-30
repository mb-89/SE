package delegation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"se/components/template"
)

// The records the commands write and the JSON they print are byte for byte what work_tickets.py's
// json.dumps wrote, so a record one language wrote the other reads unchanged and a test holds the
// Go commands to the Python original's answers: keys in their order (Obj), `", "` and `": "`
// between items without indent, two spaces of indent with it, and the text as it stands
// (ensure_ascii=False), only `"`, `\` and the control characters escaped.

// Obj is a JSON object that keeps its keys' order.
type Obj struct {
	keys   []string
	values map[string]any
}

// O is an Obj of its key and value pairs, in order.
func O(pairs ...any) *Obj {
	o := &Obj{values: map[string]any{}}
	for i := 0; i+1 < len(pairs); i += 2 {
		o.Set(pairs[i].(string), pairs[i+1])
	}
	return o
}

// Set sets key, appending it where it is new.
func (o *Obj) Set(key string, value any) *Obj {
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
	return o
}

// Get is the value at key, nil where it has none.
func (o *Obj) Get(key string) any {
	if o == nil {
		return nil
	}
	return o.values[key]
}

// Has is whether key is set.
func (o *Obj) Has(key string) bool {
	if o == nil {
		return false
	}
	_, ok := o.values[key]
	return ok
}

// Keys are the keys in order.
func (o *Obj) Keys() []string { return append([]string(nil), o.keys...) }

// MarshalJSON writes the Obj compactly, for encoding/json callers.
func (o *Obj) MarshalJSON() ([]byte, error) { return []byte(Dumps(o, false)), nil }

// UnmarshalJSON reads an object keeping its keys' order.
func (o *Obj) UnmarshalJSON(data []byte) error {
	v, err := Loads(string(data))
	if err != nil {
		return err
	}
	read, ok := v.(*Obj)
	if !ok {
		return fmt.Errorf("no JSON object")
	}
	*o = *read
	return nil
}

// Loads reads JSON as Python's json.loads does for the shapes the commands read: objects as Obj,
// arrays as []any, numbers as json.Number, strings, booleans and nil.
func Loads(text string) (any, error) {
	d := json.NewDecoder(strings.NewReader(text))
	d.UseNumber()
	v, err := readValue(d)
	if err == nil {
		if _, extra := d.Token(); extra == nil {
			err = fmt.Errorf("Extra data")
		}
	}
	if err != nil {
		if py := template.PythonJSONError(text); py != nil {
			return nil, py
		}
		return nil, err
	}
	return v, nil
}

func readValue(d *json.Decoder) (any, error) {
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch t := t.(type) {
	case json.Delim:
		switch t {
		case '{':
			o := O()
			for d.More() {
				k, err := d.Token()
				if err != nil {
					return nil, err
				}
				v, err := readValue(d)
				if err != nil {
					return nil, err
				}
				o.Set(k.(string), v)
			}
			_, err := d.Token()
			return o, err
		case '[':
			list := []any{}
			for d.More() {
				v, err := readValue(d)
				if err != nil {
					return nil, err
				}
				list = append(list, v)
			}
			_, err := d.Token()
			return list, err
		}
		return nil, fmt.Errorf("unexpected %v", t)
	default:
		return t, nil
	}
}

// Dumps is Python's json.dumps(v, ensure_ascii=False), with indent=2 where indent is set.
func Dumps(v any, indent bool) string {
	var b strings.Builder
	write(&b, v, indent, 0)
	return b.String()
}

func write(b *strings.Builder, v any, indent bool, level int) {
	open := func(c byte, empty bool) bool {
		b.WriteByte(c)
		return empty
	}
	item := func(i int) {
		if i > 0 {
			b.WriteByte(',')
			if !indent {
				b.WriteByte(' ')
			}
		}
		if indent {
			b.WriteString("\n" + strings.Repeat("  ", level+1))
		}
	}
	end := func(c byte) {
		if indent {
			b.WriteString("\n" + strings.Repeat("  ", level))
		}
		b.WriteByte(c)
	}
	switch v := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(v))
	case string:
		quote(b, v)
	case int:
		b.WriteString(strconv.Itoa(v))
	case int64:
		b.WriteString(strconv.FormatInt(v, 10))
	case json.Number:
		b.WriteString(v.String())
	case float64:
		b.WriteString(strconv.FormatFloat(v, 'f', -1, 64))
	case *Obj:
		if open('{', len(v.keys) == 0) {
			b.WriteByte('}')
			return
		}
		for i, k := range v.keys {
			item(i)
			quote(b, k)
			b.WriteString(": ")
			write(b, v.values[k], indent, level+1)
		}
		end('}')
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		o := O()
		for _, k := range keys {
			o.Set(k, v[k])
		}
		write(b, o, indent, level)
	case []string:
		list := make([]any, len(v))
		for i, s := range v {
			list[i] = s
		}
		write(b, list, indent, level)
	case []int:
		list := make([]any, len(v))
		for i, s := range v {
			list[i] = s
		}
		write(b, list, indent, level)
	case []*Obj:
		list := make([]any, len(v))
		for i, s := range v {
			list[i] = s
		}
		write(b, list, indent, level)
	case []any:
		if open('[', len(v) == 0) {
			b.WriteByte(']')
			return
		}
		for i, x := range v {
			item(i)
			write(b, x, indent, level+1)
		}
		end(']')
	default:
		data, _ := json.Marshal(v)
		var compact bytes.Buffer
		_ = json.Compact(&compact, data)
		parsed, err := Loads(compact.String())
		if err != nil {
			b.WriteString(compact.String())
			return
		}
		write(b, parsed, indent, level)
	}
}

// quote writes s as Python's json.dumps does with ensure_ascii=False.
func quote(b *strings.Builder, s string) {
	b.WriteByte('"')
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\f':
			b.WriteString(`\f`)
		case r < 0x20:
			fmt.Fprintf(b, `\u%04x`, r)
		default:
			b.WriteString(s[:size])
		}
		s = s[size:]
	}
	b.WriteByte('"')
}

// Str is v as text: a string as it stands, a number in its digits, nil as "".
func Str(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	case json.Number:
		return v.String()
	case bool:
		if v {
			return "True"
		}
		return "False"
	case int:
		return strconv.Itoa(v)
	default:
		return Dumps(v, false)
	}
}

// Int is v as an integer, 0 where it is none.
func Int(v any) int {
	switch v := v.(type) {
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			f, _ := v.Float64()
			return int(f)
		}
		return int(n)
	case int:
		return v
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(v))
		return n
	case bool:
		if v {
			return 1
		}
	}
	return 0
}

// truthy is Python's truth of a JSON value.
func truthy(v any) bool {
	switch v := v.(type) {
	case nil:
		return false
	case bool:
		return v
	case string:
		return v != ""
	case json.Number:
		f, _ := v.Float64()
		return f != 0
	case int:
		return v != 0
	case []any:
		return len(v) > 0
	case *Obj:
		return len(v.keys) > 0
	}
	return true
}

// Copy is a shallow copy of o, its keys in their order.
func (o *Obj) Copy() *Obj {
	c := O()
	for _, k := range o.Keys() {
		c.Set(k, o.Get(k))
	}
	return c
}
