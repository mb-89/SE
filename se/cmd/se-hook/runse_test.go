package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

// fakeSE is the variable that makes the test program stand in for se: it prints its stdin and ends with the code.
const fakeSE = "SE_HOOK_TEST_EXIT"

func TestMain(m *testing.M) {
	if v := os.Getenv(fakeSE); v != "" {
		code, _ := strconv.Atoi(v)
		b := new(bytes.Buffer)
		_, _ = b.ReadFrom(os.Stdin)
		fmt.Printf("se %s: %s\n", strings.Join(os.Args[1:], " "), b)
		os.Exit(code)
	}
	os.Exit(m.Run())
}

// CI1.3 T1: se-hook --se runs se as hooks/pre.sh did. Exit 0 and 2 pass through with se's output; any other end,
// and a missing se, give the critical line, and the call passes (exit 0).
func TestRunSEKeepsTheVerdicts(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		exe  string
		exit string
		code int
		out  string
	}{
		{self, "0", 0, "se hook PreToolUse: {}\n"},
		{self, "2", 2, "se hook PreToolUse: {}\n"},
		{self, "1", 0, "se hook PreToolUse: {}\ncritical: SE is not running (exit 1); remedy: RUNME setup repair\n"},
		{"", "0", 0, "critical: SE is not running (exit 1); remedy: RUNME setup repair\n"},
	} {
		t.Setenv(fakeSE, c.exit)
		var out, errs bytes.Buffer
		code := runSE(c.exe, []string{"hook", "PreToolUse"}, strings.NewReader("{}"), &out, &errs)
		if code != c.code || out.String() != c.out {
			t.Errorf("se %q exit %s: %d %q; want %d %q", c.exe, c.exit, code, out.String(), c.code, c.out)
		}
	}
}
