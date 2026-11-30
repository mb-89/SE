// Package pyjson reads and writes JSON as Python's json module does, so a page or a deck built in
// Go carries the bytes the Python build wrote: Decode keeps an object's keys in their order
// (json.loads gives a dict in the text's order) and a number as its literal, and Dumps writes as
// json.dumps does, with its separators (", " and ": "), its indent, and ensure_ascii's escapes or
// none, never Go's HTML escaping.
package pyjson

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Pair is one key of an Object and its value.
type Pair struct {
	Key   string
	Value any
}

// Object is a JSON object with its keys in order.
type Object []Pair

// Get is the value of key, and whether the object holds it.
func (o Object) Get(key string) (any, bool) {
	for _, p := range o {
		if p.Key == key {
			return p.Value, true
		}
	}
	return nil, false
}

// Value is the value of key, nil where the object lacks it.
func (o Object) Value(key string) any { v, _ := o.Get(key); return v }

// Set sets key to value: in its place where the object holds it, else last.
func (o *Object) Set(key string, value any) {
	for i, p := range *o {
		if p.Key == key {
			(*o)[i].Value = value
			return
		}
	}
	*o = append(*o, Pair{key, value})
}

// SetDefault is Python's dict.setdefault: the value of key, set to value first where absent.
func (o *Object) SetDefault(key string, value any) any {
	if v, ok := o.Get(key); ok {
		return v
	}
	o.Set(key, value)
	return value
}

// Decode reads one JSON text: an object as an Object, an array as []any, a number as json.Number,
// a string, a bool or nil; an error where it is no JSON or holds more than one value.
func Decode(text string) (any, error) {
	if !utf8.ValidString(text) {
		return nil, fmt.Errorf("the text is not UTF-8")
	}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	value, err := decode(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("extra data after the JSON value")
	}
	return value, nil
}

func decode(d *json.Decoder) (any, error) {
	token, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch t := token.(type) {
	case json.Delim:
		switch t {
		case '{':
			object := Object{}
			for d.More() {
				key, err := d.Token()
				if err != nil {
					return nil, err
				}
				value, err := decode(d)
				if err != nil {
					return nil, err
				}
				object.Set(key.(string), value)
			}
			_, err := d.Token()
			return object, err
		case '[':
			list := []any{}
			for d.More() {
				value, err := decode(d)
				if err != nil {
					return nil, err
				}
				list = append(list, value)
			}
			_, err := d.Token()
			return list, err
		}
		return nil, fmt.Errorf("unexpected %v", t)
	default:
		return token, nil
	}
}

// Options are json.dumps's: Indent (0: one line; Python's indent=None), ASCII (ensure_ascii, its
// default), SortKeys.
type Options struct {
	Indent   int
	ASCII    bool
	SortKeys bool
}

// Dumps writes v as json.dumps(v, ...) with options o. A map[string]any is written with its keys
// sorted (Go keeps no order); an Object in its order.
func Dumps(v any, o Options) string {
	var b bytes.Buffer
	write(&b, v, o, 0)
	return b.String()
}

// Compact is json.dumps(v, ensure_ascii=False) on one line.
func Compact(v any) string { return Dumps(v, Options{}) }

func write(b *bytes.Buffer, v any, o Options, depth int) {
	newline := func(level int) {
		if o.Indent > 0 {
			b.WriteByte('\n')
			b.WriteString(strings.Repeat(" ", o.Indent*level))
		}
	}
	item := ", "
	if o.Indent > 0 {
		item = ","
	}
	switch t := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if t {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case string:
		writeString(b, t, o.ASCII)
	case json.Number:
		b.WriteString(number(t))
	case int:
		b.WriteString(strconv.Itoa(t))
	case int64:
		b.WriteString(strconv.FormatInt(t, 10))
	case float64:
		b.WriteString(Float(t))
	case Object:
		pairs := t
		if o.SortKeys {
			pairs = append(Object{}, t...)
			sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].Key < pairs[j].Key })
		}
		if len(pairs) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteByte('{')
		for i, p := range pairs {
			if i > 0 {
				b.WriteString(item)
			}
			newline(depth + 1)
			writeString(b, p.Key, o.ASCII)
			b.WriteString(": ")
			write(b, p.Value, o, depth+1)
		}
		newline(depth)
		b.WriteByte('}')
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		object := Object{}
		for _, k := range keys {
			object = append(object, Pair{k, t[k]})
		}
		write(b, object, o, depth)
	case []string:
		list := make([]any, len(t))
		for i, s := range t {
			list[i] = s
		}
		write(b, list, o, depth)
	case []any:
		if len(t) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteByte('[')
		for i, x := range t {
			if i > 0 {
				b.WriteString(item)
			}
			newline(depth + 1)
			write(b, x, o, depth+1)
		}
		newline(depth)
		b.WriteByte(']')
	default:
		panic(fmt.Sprintf("pyjson: Dumps cannot write a %T", v))
	}
}

var integerLiteral = regexp.MustCompile(`^-?[0-9]+$`)

// number writes a number read as Python writes it back: an integer as its digits, any other as
// Python's float repr.
func number(n json.Number) string {
	text := string(n)
	if integerLiteral.MatchString(text) {
		if strings.TrimLeft(strings.TrimPrefix(text, "-"), "0") == "" {
			return "0"
		}
		return text
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil && !math.IsInf(f, 0) {
		return text
	}
	return Float(f)
}

// Float is Python's repr of a float, as json.dumps writes one: its shortest digits, fixed between
// 1e-4 and 1e16 with at least one decimal, else with an exponent of at least two digits.
func Float(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	}
	sign := ""
	if math.Signbit(f) {
		sign, f = "-", -f
	}
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(f, 'e', -1, 64), "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	power, _ := strconv.Atoi(exponent)
	point := power + 1 // the value is 0.<digits> times ten to point
	if point <= -4 || point > 16 {
		text := digits[:1]
		if len(digits) > 1 {
			text += "." + digits[1:]
		}
		sign2 := "+"
		if power < 0 {
			sign2, power = "-", -power
		}
		return fmt.Sprintf("%s%se%s%02d", sign, text, sign2, power)
	}
	switch {
	case point <= 0:
		return sign + "0." + strings.Repeat("0", -point) + digits
	case point >= len(digits):
		return sign + digits + strings.Repeat("0", point-len(digits)) + ".0"
	}
	return sign + digits[:point] + "." + digits[point:]
}

// MarshalJSON writes the object as json.dumps does, its keys in their order.
func (o Object) MarshalJSON() ([]byte, error) { return []byte(Dumps(o, Options{ASCII: true})), nil }

func writeString(b *bytes.Buffer, s string, ascii bool) {
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			switch {
			case r < 0x20:
				fmt.Fprintf(b, `\u%04x`, r)
			case ascii && r > 0x7e:
				if r > 0xffff {
					hi, lo := utf16.EncodeRune(r)
					fmt.Fprintf(b, `\u%04x\u%04x`, hi, lo)
				} else {
					fmt.Fprintf(b, `\u%04x`, r)
				}
			default:
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
}
