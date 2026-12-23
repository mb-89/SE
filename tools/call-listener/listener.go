// serves: F60

package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

// The words of the tool.
const (
	wordStart = "start"
	wordStop  = "stop"
	wordCheck = "check"
)

// The errors of the tool (DEC-U81): each ID stands once in the code.
const (
	errSystem   = "call-listener.unsupported-system"
	errWord     = "call-listener.unknown-word"
	errNotBuilt = "call-listener.not-built"
	errList     = "call-listener.list-failed"
)

// The exit codes.
const (
	exitDone    = 0
	exitNoRoute = 1
	exitError   = 2
)

// reminder is the last line of each answer that leads to a call (F60.b).
const reminder = "Tell the others on the call that an agent follows it."

// fault is an error of the tool: its ID, what is wrong, and what helps.
type fault struct{ id, what, remedy string }

func (f fault) Error() string {
	return fmt.Sprintf("call-listener: error %s: %s. Remedy: %s.", f.id, f.what, f.remedy)
}

// run does one call of the tool on the system goos, and gives the exit code. The system comes first, for each word: on
// another one nothing else happens, and open, which gives the audio devices, is not called.
func run(goos string, args []string, open func() (sound, error), stdout, stderr io.Writer) int {
	code, err := answer(goos, args, open, stdout)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	return code
}

func answer(goos string, args []string, open func() (sound, error), stdout io.Writer) (int, error) {
	if goos != "windows" {
		return 0, fault{errSystem, "the call listener runs on Windows only, and this system is " + goos + "; it records the Windows audio devices",
			"run it on a Windows computer"}
	}
	words := []string{wordStart, wordStop, wordCheck}
	word := ""
	if len(args) > 0 {
		word = args[0]
	}
	if !slices.Contains(words, word) || len(args) > 1 {
		what := "no word is given"
		if len(args) > 0 {
			what = fmt.Sprintf("%q is no word of the call listener", strings.Join(args, " "))
		}
		return 0, fault{errWord, what, "use " + strings.Join(words[:len(words)-1], ", ") + " or " + words[len(words)-1]}
	}
	if word != wordCheck {
		return 0, fault{errNotBuilt, "the call microphone is not built yet", "update SE once it is there; check works now"}
	}
	ds, err := list(open)
	if err != nil {
		return 0, err
	}
	lines, ready := report(ds)
	fmt.Fprintln(stdout, strings.Join(append(lines, reminder), "\n"))
	if !ready {
		return exitNoRoute, nil
	}
	return exitDone, nil
}

// sound is the audio of the computer.
type sound interface {
	// devices gives every recording and playback device, those too that are switched off or not plugged in.
	devices() ([]device, error)
	close()
}

// list reads the devices once.
func list(open func() (sound, error)) ([]device, error) {
	s, err := open()
	var ds []device
	if err == nil {
		defer s.close()
		ds, err = s.devices()
	}
	if err != nil {
		first, _, _ := strings.Cut(err.Error(), "\n")
		return nil, fault{errList, "the audio devices cannot be listed: " + first, "check that the service Windows Audio runs (services.msc), then try again"}
	}
	return ds, nil
}
