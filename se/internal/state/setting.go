package state

import (
	"strconv"
	"strings"

	sio "se/internal/io"
)

// Setting is the value of key in force in the chat (C04) and the layer it comes from: the chat file beats the
// project file (se.toml) beats def, the default the reading element declares.
// Not built yet: the check of a layer against the op log (a changed file that `se config` did not log).
func Setting(f sio.Files, chat, key, def string) (value, layer string) {
	if chat != "" && !strings.ContainsAny(chat, `/\`) && chat != ".." {
		if v, ok := settings(f, ".se/sessions/"+chat+".toml")[key]; ok {
			return v, "chat"
		}
	}
	if v, ok := settings(f, "se.toml")[key]; ok {
		return v, "project"
	}
	return def, "default"
}

// settings reads a settings file in the part of TOML 1.0 that SE writes: one `key = value` per line, dotted keys,
// strings, booleans and integers; a table header adds its name to the keys under it. A missing file has no keys.
func settings(f sio.Files, p string) map[string]string {
	b, err := f.Read(p)
	if err != nil {
		return nil
	}
	out, table := map[string]string{}, ""
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			table = strings.TrimSpace(strings.Trim(l, "[]")) + "."
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok || strings.HasPrefix(l, "#") {
			continue
		}
		v = strings.TrimSpace(v)
		switch {
		case strings.HasPrefix(v, `"`):
			q, err := strconv.QuotedPrefix(v)
			if err != nil {
				continue
			}
			v, _ = strconv.Unquote(q)
		case strings.HasPrefix(v, "'"):
			v, _, _ = strings.Cut(v[1:], "'")
		default:
			v, _, _ = strings.Cut(v, "#")
			v = strings.TrimSpace(v)
		}
		out[table+strings.TrimSpace(k)] = v
	}
	return out
}
