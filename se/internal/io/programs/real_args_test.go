package programs

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

// echoEnv makes the test binary the echo program of TestRealQuotedArgumentArrives.
const echoEnv = "SE_PR1_ECHO"

// toolEnv makes the test binary the tool of TestRealTool: arguments to standard output, a line of the input to standard
// error, exit 4.
const toolEnv = "SE_TL1_TOOL"

// TestMain runs the echo program when the test binary is started as one: it writes its arguments and the two
// hub variables as JSON and ends.
func TestMain(m *testing.M) {
	taker()
	if os.Getenv(echoEnv) == "1" {
		b, _ := json.Marshal(map[string]any{"args": os.Args[1:],
			"token": os.Getenv("SE_WORKSPACE_TOKEN"), "workspace": os.Getenv("SE_WORKSPACE")})
		fmt.Print(string(b))
		os.Exit(0)
	}
	if os.Getenv(toolEnv) == "1" {
		l, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		fmt.Print(strings.Join(os.Args[1:], "|") + "|")
		fmt.Fprint(os.Stderr, strings.TrimSpace(l))
		os.Exit(4)
	}
	os.Exit(m.Run())
}

// T12, the card on the real machine: the hard arguments arrive unchanged in a started program, and the program gets
// the token and the workspace of the bus in place of the inherited ones. On Windows the same test checks the
// command line of WindowsCommandLine.
func TestRealQuotedArgumentArrives(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	r := Real{List: []string{exe}, Env: append(os.Environ(), echoEnv+"=1", "SE_WORKSPACE_TOKEN=inherited"),
		Hub: func() map[string]string {
			return map[string]string{"SE_WORKSPACE_TOKEN": "tok-1", "SE_WORKSPACE": "brake-rig-1a2b3c4d"}
		}}
	args := slices.Clone(hard)
	res, err := r.Run(exe, args, "")
	if err != nil || res.Exit != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	var got struct {
		Args             []string
		Token, Workspace string
	}
	if err := json.Unmarshal([]byte(res.Stdout), &got); err != nil {
		t.Fatalf("%v: %s", err, res.Stdout)
	}
	if !slices.Equal(got.Args, args) {
		t.Errorf("the arguments arrived as\n%q\nwant\n%q", got.Args, args)
	}
	if got.Token != "tok-1" || got.Workspace != "brake-rig-1a2b3c4d" {
		t.Errorf("the hub variables: %+v", got)
	}
}
