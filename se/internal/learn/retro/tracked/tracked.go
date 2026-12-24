// Package tracked knows a report of a retro by its path. The checks of a commit ask it, and need nothing else of the retro.
package tracked

import (
	"path"
	"regexp"
	"strings"
)

// IsFile says whether p is a report of a retro, which no commit adds (F57.h): a file in docs/retros/ or docs/retro/, or one
// named retro.md or retro-<n>.md in any folder. The reports that SE keeps in .se/ are none: Git ignores them.
func IsFile(p string) bool {
	p = strings.ToLower(path.Clean(strings.ReplaceAll(p, "\\", "/")))
	return !strings.HasPrefix(p, ".se/") && (strings.HasPrefix(p, "docs/retros/") || strings.HasPrefix(p, "docs/retro/") || reportName.MatchString(path.Base(p)))
}

var reportName = regexp.MustCompile(`^retro(-\d+)?\.md$`)
