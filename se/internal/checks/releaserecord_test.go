package checks

import (
	"strings"
	"testing"
)

const goodRecord = "format: release/1\nversion: 0.4.0\nbranch: release\nreport:\n    - 'passes: all checks'\n"

// TPL1.39 (F8.f, F44.d): each fault of a release record is a finding with its line, its cause and a remedy.
func TestBrokenReleaseRecord(t *testing.T) {
	const p = ".se/releases/0.4.0.yaml"
	for name, c := range map[string]struct {
		text string
		want []string // a part of the cause of each finding
	}{
		"as SE writes it":  {goodRecord, nil},
		"with missed ones": {goodRecord + "missed: [TestReleaseTag]\n", nil},
		"three faults":     {"format: release/1\nversion: 0.5.0\nbranch: release\ndate: 2026-01-31\n", []string{"/date", "/report is nothing", "the file is named 0.4.0"}},
		"a number":         {strings.Replace(goodRecord, "0.4.0", "0.4", 1), []string{"/version", "the version is 0.4;"}},
		"an empty line":    {goodRecord + "    - ''\n", []string{"/report/1"}},
		"no fields":        {"release\n", []string{"no YAML with fields"}},
		"empty":            {"", []string{"no YAML with fields"}},
	} {
		got := ReleaseProblems(p, []byte(c.text))
		ok := len(got) == len(c.want)
		for i := range got {
			ok = ok && strings.Contains(got[i].Cause, c.want[i]) && got[i].Remedy != "" && got[i].Line > 0 && got[i].Path == p && got[i].Rule == "chk-100"
		}
		if !ok {
			t.Errorf("%s: %+v; want %q", name, got, c.want)
		}
	}
}

// chk-100: se check reads each record; one that stood there broken is old.
func TestReleaseRecordOldPlaces(t *testing.T) {
	const p = ".se/releases/0.4.0.yaml"
	bare := strings.Replace(goodRecord, "branch: release\n", "", 1)
	spares(t, "chk-100", []pastWorld{
		{"nothing changed", map[string]string{p: bare}, nil, map[string]string{p: "warning"}},
		{"a field went", map[string]string{p: goodRecord}, map[string]string{p: bare}, map[string]string{p: "error"}},
	}, nil)
}
