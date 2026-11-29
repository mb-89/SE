package timeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// This file reads and writes JSON as Python's json module does, so the Go build writes the bytes
// timeline.py wrote: an Object keeps its keys in order (a Python dict keeps its insertion order),
// a number read keeps its literal, and dumps writes as json.dumps does, with its separators, its
// indent and its escapes, never Go's HTML escaping.

// Member is one key of an Object and its value.
type Member struct {
	Key   string
	Value any
}

// Object is a JSON object with its keys in order. Its values are nil, bool, string, int,
// json.Number, float64, []string, []any, Object or a Marshaler.
type Object []Member

// Get answers the value of key and whether the object holds it.
func (o Object) Get(key string) (any, bool) {
	for _, m := range o {
		if m.Key == key {
			return m.Value, true
		}
	}
	return nil, false
}

// object builds an Object from its keys and values in turn.
func object(pairs ...any) Object {
	o := make(Object, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		o = append(o, Member{pairs[i].(string), pairs[i+1]})
	}
	return o
}

// format is how dumps writes: indent is json.dumps's indent (-1 for none), ascii its ensure_ascii.
type format struct {
	indent int
	ascii  bool
}

var (
	// compact is json.dumps(value, ensure_ascii=False), as the frontmatter writes its values.
	compact = format{indent: -1}
	// compactASCII is json.dumps(value), as the obs core configuration is written.
	compactASCII = format{indent: -1, ascii: true}
	// indented is json.dumps(value, indent=1), as the snapshot and the base fence are written.
	indented = format{indent: 1, ascii: true}
)

// dumps writes v as Python's json.dumps writes it in format f.
func dumps(v any, f format) string {
	var b strings.Builder
	write(&b, v, f, 0)
	return b.String()
}

func write(b *strings.Builder, v any, f format, level int) {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case string:
		quote(b, x, f.ascii)
	case int:
		b.WriteString(strconv.Itoa(x))
	case json.Number:
		b.WriteString(number(x))
	case float64:
		b.WriteString(pythonFloat(x))
	case []string:
		items := make([]any, len(x))
		for i, s := range x {
			items[i] = s
		}
		write(b, items, f, level)
	case []any:
		if len(x) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteByte('[')
		for i, item := range x {
			separate(b, f, level+1, i)
			write(b, item, f, level+1)
		}
		closing(b, f, level)
		b.WriteByte(']')
	case Object:
		if len(x) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteByte('{')
		for i, m := range x {
			separate(b, f, level+1, i)
			quote(b, m.Key, f.ascii)
			b.WriteString(": ")
			write(b, m.Value, f, level+1)
		}
		closing(b, f, level)
		b.WriteByte('}')
	default:
		panic(fmt.Sprintf("timeline: dumps cannot write a %T", v))
	}
}

// separate writes what comes before the i-th item of a container at level.
func separate(b *strings.Builder, f format, level, i int) {
	if f.indent < 0 {
		if i > 0 {
			b.WriteString(", ")
		}
		return
	}
	if i > 0 {
		b.WriteByte(',')
	}
	b.WriteByte('\n')
	b.WriteString(strings.Repeat(" ", f.indent*level))
}

// closing writes what comes before a container's closing bracket at level.
func closing(b *strings.Builder, f format, level int) {
	if f.indent >= 0 {
		b.WriteByte('\n')
		b.WriteString(strings.Repeat(" ", f.indent*level))
	}
}

// quote writes s as a JSON string as Python escapes it: ", \ and the control characters always,
// and with ascii every character outside printable ASCII as \uXXXX (a surrogate pair above the
// basic plane).
func quote(b *strings.Builder, s string, ascii bool) {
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
			case ascii && r > 0x7e && r > 0xffff:
				hi, lo := utf16.EncodeRune(r)
				fmt.Fprintf(b, `\u%04x\u%04x`, hi, lo)
			case ascii && r > 0x7e:
				fmt.Fprintf(b, `\u%04x`, r)
			default:
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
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
	return pythonFloat(f)
}

// pythonFloat is Python's repr of a float, as json.dumps writes one: its shortest digits, fixed
// between 1e-4 and 1e16 with at least one decimal, else with an exponent of at least two digits.
func pythonFloat(f float64) string {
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

// loads reads JSON text as Python's json.loads does: an object as an Object in the text's order
// (a repeated key keeps its first place and its last value), a number as its literal.
func loads(data []byte) (any, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("the text is not UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	value, err := decodeValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("extra data after the JSON value")
	}
	return value, nil
}

func decodeValue(d *json.Decoder) (any, error) {
	token, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch t := token.(type) {
	case json.Delim:
		switch t {
		case '{':
			o := Object{}
			for d.More() {
				key, err := d.Token()
				if err != nil {
					return nil, err
				}
				value, err := decodeValue(d)
				if err != nil {
					return nil, err
				}
				name := key.(string)
				replaced := false
				for i := range o {
					if o[i].Key == name {
						o[i].Value, replaced = value, true
						break
					}
				}
				if !replaced {
					o = append(o, Member{name, value})
				}
			}
			_, err := d.Token()
			return o, err
		case '[':
			list := []any{}
			for d.More() {
				value, err := decodeValue(d)
				if err != nil {
					return nil, err
				}
				list = append(list, value)
			}
			_, err := d.Token()
			return list, err
		}
		return nil, fmt.Errorf("unexpected %v", t)
	}
	return token, nil
}

// MarshalJSON writes the object as json.dumps does, its keys in their order.
func (o Object) MarshalJSON() ([]byte, error) { return []byte(dumps(o, compactASCII)), nil }
