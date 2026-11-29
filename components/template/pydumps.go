package template

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// pyDumps writes v as Python's json.dumps(v, indent=indent) does (indent below 0: json.dumps(v), one
// line): keys in their order, ", " and ": " between items, every character outside ASCII escaped.
func pyDumps(v any, indent int) string {
	var b strings.Builder
	writeJSON(&b, v, indent, 0)
	return b.String()
}

func writeJSON(b *strings.Builder, v any, indent, depth int) {
	newline := func(level int) {
		if indent < 0 { // json.dumps without indent: one line, ", " between items
			return
		}
		b.WriteByte('\n')
		b.WriteString(strings.Repeat(" ", indent*level))
	}
	switch value := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(value))
	case string:
		b.WriteString(asciiQuote(value))
	case int:
		b.WriteString(strconv.Itoa(value))
	case int64:
		b.WriteString(strconv.FormatInt(value, 10))
	case float64:
		if value == math.Trunc(value) && math.Abs(value) < 1e16 {
			b.WriteString(strconv.FormatFloat(value, 'f', 1, 64))
		} else {
			b.WriteString(strconv.FormatFloat(value, 'g', -1, 64))
		}
	case Object:
		if len(value) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteByte('{')
		for i, pair := range value {
			if i > 0 {
				b.WriteByte(',')
				if indent < 0 {
					b.WriteByte(' ')
				}
			}
			newline(depth + 1)
			b.WriteString(asciiQuote(pair.Key))
			b.WriteString(": ")
			writeJSON(b, pair.Value, indent, depth+1)
		}
		newline(depth)
		b.WriteByte('}')
	case []any:
		if len(value) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteByte('[')
		for i, item := range value {
			if i > 0 {
				b.WriteByte(',')
				if indent < 0 {
					b.WriteByte(' ')
				}
			}
			newline(depth + 1)
			writeJSON(b, item, indent, depth+1)
		}
		newline(depth)
		b.WriteByte(']')
	case []string:
		items := make([]any, len(value))
		for i, item := range value {
			items[i] = item
		}
		writeJSON(b, items, indent, depth)
	default:
		data, err := json.Marshal(value)
		if err != nil {
			b.WriteString("null")
			return
		}
		decoded, err := pyJSON(string(data))
		if err != nil {
			b.Write(data)
			return
		}
		writeJSON(b, decoded, indent, depth)
	}
}

// asciiQuote is a string as Python's json.dumps writes it with ensure_ascii.
func asciiQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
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
		case r < 0x20 || r > 0x7f && r < 0x10000:
			fmt.Fprintf(&b, `\u%04x`, r)
		case r >= 0x10000:
			r -= 0x10000
			fmt.Fprintf(&b, `\u%04x\u%04x`, 0xd800+(r>>10), 0xdc00+(r&0x3ff))
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
