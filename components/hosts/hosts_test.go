package hosts_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"se/components/hosts"
)

func env(kv map[string]string) hosts.Lookup {
	return func(name string) (string, bool) { v, ok := kv[name]; return v, ok }
}

func seTable(t *testing.T) hosts.Table {
	t.Helper()
	table, err := hosts.Read(filepath.Join("..", "..", "scripts", "hosts.sh"))
	if err != nil {
		t.Fatal(err)
	}
	return table
}

// SE's own table reads as scripts/hosts.py reads it: every line a table, its entries words.
func TestSEsHostTableReadsAsHostsPyReadsIt(t *testing.T) {
	table := seTable(t)
	for _, name := range []string{"SE_PROJECT_VARIABLES", "SE_HOST_MARKS", "SE_HOOK_HOSTS", "SE_CLOUD_MARKS",
		"SE_PAYLOAD_HOST", "SE_PAYLOAD_KEYS"} {
		if len(table[name]) == 0 {
			t.Fatalf("scripts/hosts.sh names no %s", name)
		}
	}
	if table.PayloadHost() != "se_host" {
		t.Fatal(table.PayloadHost())
	}
}

func TestAMarkIsAValueInAnyCaseOrAVariableSetAndNotEmpty(t *testing.T) {
	table := hosts.Parse("SE_CLOUD_MARKS=(claude:REMOTE=true ci:CI ci:OTHER=1)\r\n")
	cases := []struct {
		env  map[string]string
		want []string
	}{
		{map[string]string{"REMOTE": "TRUE"}, []string{"claude"}},
		{map[string]string{"REMOTE": "yes", "CI": ""}, nil},
		{map[string]string{"CI": "x", "OTHER": "1"}, []string{"ci"}},
	}
	for _, c := range cases {
		if got := table.Marked("SE_CLOUD_MARKS", env(c.env)); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%v: %v, want %v", c.env, got, c.want)
		}
	}
}

// Copilot's payloads (scripts/hosts.sh): its camelCase fields go to snake_case, which makes the
// payload Copilot's, as the hook file's variable does; every other byte stays.
func TestAPayloadGoesToSnakeCaseAndNamesItsHost(t *testing.T) {
	table := seTable(t)
	text, host := table.Payload(`{"sessionId":"s1","timestamp":1,"cwd":"/p","toolName":"bash","toolArgs":"{}"}`, env(nil))
	if text != `{"session_id":"s1","timestamp":1,"cwd":"/p","tool_name":"bash","toolArgs":"{}"}` || host != "copilot" {
		t.Fatal(text, host)
	}
	claude := `{"session_id":"s1","hook_event_name":"Stop"}`
	if text, host := table.Payload(claude, env(nil)); text != claude || host != "claude" {
		t.Fatal(text, host)
	}
	if _, host := table.Payload(claude, env(map[string]string{"SE_HOOK_HOST": "copilot"})); host != "copilot" {
		t.Fatal(host)
	}
	if _, host := table.Payload(claude, env(map[string]string{"SE_HOOK_HOST": "claude"})); host != "claude" {
		t.Fatal(host)
	}
}

func TestTheProjectIsTheVariableThenTheCwdThenTheWorkingDirectory(t *testing.T) {
	table := seTable(t)
	type answer struct{ project, from string }
	for _, c := range []struct {
		env  map[string]string
		cwd  string
		want answer
	}{
		{map[string]string{"CLAUDE_PROJECT_DIR": "/v"}, "/c", answer{"/v", hosts.FromVariable}},
		{map[string]string{"CLAUDE_PROJECT_DIR": ""}, "/c", answer{"/c", hosts.FromCwd}},
		{nil, "", answer{"/pwd", hosts.FromPwd}},
	} {
		p, from := table.Project(env(c.env), c.cwd, "/pwd")
		if (answer{p, from}) != c.want {
			t.Fatalf("%v %q: %v %v", c.env, c.cwd, p, from)
		}
	}
}
