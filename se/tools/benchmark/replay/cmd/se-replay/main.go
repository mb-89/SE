// Command se-replay replays a recorded session through today's SE (BM1.1): se-replay <recording folder>. The folder
// holds events.jsonl and <session>.log. It writes the report (replay/1) on standard output: exit 0 with the same
// verdicts, 1 when they differ, 2 on an error. It times each hook call with the real clock: the benchmark may
// measure time. Its own log line goes to the project's session logs in the state folder.
package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/logfile"
	"se/internal/io/osdoor"
	"se/internal/io/vcs"
	selog "se/internal/log"
	"se/tools/benchmark/replay"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Fprintln(os.Stderr, "usage: se-replay <recording folder>\n"+
			"The folder holds events.jsonl (one hook event per line) and <session>.log (the session's log).")
		os.Exit(2)
	}
	modules := hub.InstalledDir(map[string]string{hub.ModulesEnv: os.Getenv(hub.ModulesEnv), "HOME": os.Getenv("HOME"),
		"USERPROFILE": os.Getenv("USERPROFILE")})
	o := replay.Options{Modules: files.Folder(modules), Clock: clock.Real{}, Version: version(), Responders: replay.Responders()}
	if s, err := store(); err == nil {
		o.Store = s
	} else {
		fmt.Fprintln(os.Stderr, "warning: the replay's log line stays in memory: "+err.Error())
	}
	os.Exit(replay.Command(files.Folder(os.Args[1]), o, os.Stdout, os.Stderr))
}

// store gives the log store of the project around the working folder (LOG1 D1).
func store() (selog.Store, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	top := vcs.Top(dir)
	logs, err := logfile.StateDir(osdoor.Real{}, hub.Workspace(top))
	if err != nil {
		return nil, err
	}
	return logfile.Open(logs, top, selog.Head)
}

// version gives SE's version from the build: the module version, else the commit, else "dev".
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" && len(s.Value) >= 12 {
			return s.Value[:12]
		}
	}
	return "dev"
}
