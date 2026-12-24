package vcs

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/io/vcs/gitwords"
)

// gitEnv names the git of the machine for the git of a test. The git of a test is a copy of this test program with the
// name of git: a program runs on each system, and a shell script does not.
const gitEnv = "SE_TEST_GIT"

// init is the git of a test, where this program runs with its name. The files beside it say what it does before it
// passes the call on:
//   - log: it writes the words of the call there, one line for each start;
//   - hang: it removes the file and hangs, when the words of the call hold the text of the file;
//   - slow: it takes 4 seconds, when the words of the call hold the text of the file;
//   - add and commit: at the start with this number it adds all files of the repository that the file repo names, or
//     commits what is in the index.
//
// The variables SE_COUNT and SE_FAIL name a file that counts the starts, and the start that fails.
func init() {
	self, err := os.Executable()
	if err != nil || strings.TrimSuffix(filepath.Base(self), ".exe") != "git" {
		return
	}
	os.Exit(actAsGit(filepath.Dir(self), os.Args[1:]))
}

func actAsGit(dir string, args []string) int {
	words := strings.Join(args, " ")
	if hang := filepath.Join(dir, "hang"); holds(hang, words) && os.Remove(hang) == nil {
		time.Sleep(30 * time.Second)
	}
	if holds(filepath.Join(dir, "slow"), words) {
		time.Sleep(4 * time.Second)
	}
	if count := os.Getenv("SE_COUNT"); count != "" {
		b, _ := os.ReadFile(count)
		n, _ := strconv.Atoi(string(b))
		if err := os.WriteFile(count, []byte(strconv.Itoa(n+1)), 0o600); err != nil {
			return say(err)
		}
		if strconv.Itoa(n+1) == os.Getenv("SE_FAIL") {
			return say(errors.New("fatal: the disk is full"))
		}
	}
	log, err := os.OpenFile(filepath.Join(dir, "log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return say(err)
	}
	_, err = log.WriteString(words + "\n")
	if err = errors.Join(err, log.Close()); err != nil {
		return say(err)
	}
	if repo, err := os.ReadFile(filepath.Join(dir, "repo")); err == nil {
		b, _ := os.ReadFile(filepath.Join(dir, "log"))
		n := strconv.Itoa(bytes.Count(b, []byte("\n")))
		for _, do := range [][]string{{"add", "-A"}, {"commit", "-q", "-m", "more"}} {
			if at, _ := os.ReadFile(filepath.Join(dir, do[0])); string(at) == n {
				c := exec.Command(os.Getenv(gitEnv), append([]string{"-C", string(repo), "-c", "user.name=a", "-c", "user.email=a@example.invalid"}, do...)...)
				for _, v := range os.Environ() {
					if !strings.HasPrefix(v, "GIT_INDEX_FILE=") {
						c.Env = append(c.Env, v)
					}
				}
				c.Stdout, c.Stderr = os.Stderr, os.Stderr
				_ = c.Run()
			}
		}
	}
	c := exec.Command(os.Getenv(gitEnv), args...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); c.ProcessState == nil {
		return say(err)
	}
	return c.ProcessState.ExitCode()
}

// holds says whether the file is there and the words hold its text.
func holds(file, words string) bool {
	b, err := os.ReadFile(file)
	return err == nil && strings.Contains(" "+words+" ", string(b))
}

func say(err error) int {
	fmt.Fprintln(os.Stderr, err)
	return 128
}

// testGit puts the git of a test first on the PATH, and gives its folder and the git of the machine.
func testGit(t *testing.T) (dir, git string) {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	dir = t.TempDir()
	name := filepath.Join(dir, "git")
	if e := filepath.Ext(self); e == ".exe" { // of this test program on Windows
		name += e
	}
	if err := os.WriteFile(name, b, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(gitEnv, git)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir, git
}

// counted puts a git first on the PATH that notes each start, and gives the function that takes the notes.
func counted(t *testing.T) (n func() []string) {
	t.Helper()
	dir, _ := testGit(t)
	log := filepath.Join(dir, "log")
	return func() []string {
		b, _ := os.ReadFile(log)
		_ = os.Remove(log)
		return gitwords.Lines(string(b))
	}
}
