package start

import (
	"os"
	"os/exec"
)

// Detached starts argv in dir and leaves it running: the background update check outlives the
// greeting that started it. Its standard streams are closed; on Windows it gets a console of its
// own without a window (detachedFlags), so the git and gh it runs share that hidden console.
func Detached(dir string, argv []string) error {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.SysProcAttr = detachedAttr()
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// Real is the World of a real start: the wall clock, a detached background check, programs as
// child processes with the loaders' environment, the core's names live.
func Real() World {
	return World{Now: wallNow, Spawn: Detached, Run: Loader, Feed: LoaderFed, Live: CoreWork, Env: os.Getenv, Self: Self(), Probe: Probes}
}
