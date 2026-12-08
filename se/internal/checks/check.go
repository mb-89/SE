// Package checks is E6 Checks.
package checks

import (
	"path"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
)

// Check is `se check <path>` (C17). Built so far: the prose check of the person's Markdown files, up to running
// Vale. SE's own stored files (C41) and other kinds of file get checks that are not built yet.
func Check(x sio.IO, args []string) cli.Answer {
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return cli.Stub
	}
	p := args[0]
	if path.Ext(p) != ".md" || files.Default.Owner(p) != "" {
		return cli.Stub
	}
	if _, err := x.Programs.Run("vale", []string{"--output=JSON", p}, ""); err != nil {
		f := Finding{Rule: "se-001", Path: p, Severity: "critical", Cause: "vale did not run (" + err.Error() + ")",
			Remedy: "se install --repair"}
		if err := report(x.Files, f); err != nil {
			f.Cause += " and the finding was not kept (" + err.Error() + ")"
		}
		return cli.Fail(f.Cause, f.Remedy)
	}
	return cli.Stub // reading Vale's findings
}
