package guard

import "testing"

// PG4 (F56.e): an agent sends no press to a page of SE from a command. A person's button does.
func TestSentinelBlocksAForgedPress(t *testing.T) {
	h := served(t, "")
	const page = "http://127.0.0.1:4711/page/retro"
	for line, blocked := range map[string]bool{
		`curl -X POST -d "{}" "` + page + `/arm?t=1"`:    true,
		`curl --json @x.json ` + page + `/confirm?t=1`:   true,
		`wget --post-data=x ` + page + `/confirm`:        true,
		`python3 press.py ` + page + `/confirm`:          true,
		`pwsh press.ps1 ` + page + `/arm`:                true,
		`curl ` + page + `?t=1`:                          false,
		`curl https://example.org/api/confirm`:           false,
		`grep -rn /page/retro/confirm se/internal/pages`: false,
	} {
		v := verdict(t, h, action("agent", "hook", "bash", line))
		if v.Allow == blocked || blocked && (v.Guard != "pages.act-forge" || v.Remedy != "ask the person to press the button on the page") {
			t.Errorf("%s: %+v", line, v)
		}
	}
	if v := verdict(t, h, action("agent", "hook", "bash", `node -e "fetch('`+page+`/confirm', {method: 'POST'})"`)); v.Allow {
		t.Errorf("node: %+v", v)
	}
}
