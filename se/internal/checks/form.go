package checks

import (
	"bytes"
	"path"
	"slices"

	"se/internal/checks/store"
	"se/internal/checks/testfile"
	sio "se/internal/io"
	"se/internal/items"
)

// This file is the rule of the one form of a text file: UTF-8 without a mark at its start, and one kind of line end. A tool that
// writes another form breaks each check that compares bytes, and the reader sees no difference.

// texts gives the endings of the files that people and agents write as text.
func texts() []string {
	return []string{".md", ".yaml", ".yml", ".json", ".cue", ".txt", ".html", ".css", ".sh", ".xml", ".svg", ".mod"}
}

// needsMark gives the endings of files whose own tools want the mark at the start: PowerShell 5.1, Visual Studio and Excel.
func needsMark() []string { return []string{".cs", ".ps1", ".psm1", ".csv"} }

// isText says whether the rule reads the file at p. A planted file of a test keeps its form.
func isText(p string) bool {
	return (testfile.Code(p) || slices.Contains(texts(), path.Ext(p))) && !slices.Contains(needsMark(), path.Ext(p)) && !items.Planted(p)
}

// otherForm gives the finding of a text file in another form; none for a right one.
func otherForm(_ sio.IO, _ *checkRun, p string, b []byte) []store.Finding {
	is := func(line int, cause, remedy string) []store.Finding {
		return []store.Finding{{Line: line, Cause: cause, Remedy: remedy}}
	}
	switch {
	case bytes.HasPrefix(b, []byte("\xff\xfe")), bytes.HasPrefix(b, []byte("\xfe\xff")):
		return is(1, p+" is UTF-16, so most tools cannot read it", "write it again as UTF-8; in PowerShell 5.1, > and Out-File write UTF-16")
	case bytes.HasPrefix(b, []byte("\xef\xbb\xbf")):
		return is(1, p+" starts with a byte order mark, which no reader sees", "take the first three bytes out; in PowerShell 5.1, -Encoding utf8 writes them")
	}
	crlf := bytes.Count(b, []byte("\r\n"))
	if crlf == 0 || crlf == bytes.Count(b, []byte("\n")) { // a checkout on Windows can have the one kind in the whole file
		return nil
	}
	return is(1+bytes.Count(b[:bytes.Index(b, []byte("\r\n"))], []byte("\n")), p+" mixes two kinds of line ends, LF and CRLF", "write each line end as LF")
}
