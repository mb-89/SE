package values

import (
	"path"
	"strings"
)

// FromTop gives the target of a link on the page p as a path from the top of the project, when it starts with ./ or ../ and so
// counts from the folder of the page. Any other target stays as written. An anchor (#) and an alias (|) stay behind it.
func FromTop(p, target string) string {
	name, rest := target, ""
	if i := strings.IndexAny(target, "#|"); i >= 0 {
		name, rest = target[:i], target[i:]
	}
	if name = strings.TrimSpace(name); !strings.HasPrefix(name, "./") && !strings.HasPrefix(name, "../") {
		return target
	}
	return path.Join(path.Dir(p), name) + rest
}
