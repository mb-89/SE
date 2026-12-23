package main

import (
	"path/filepath"
	"testing"

	"se/internal/hub"
	sio "se/internal/io"
)

// HUB1.10: a program that is not at the path of the installed SE works in a runtime folder of its own, and the programs
// that it starts find theirs by themselves. SE_HUB_DIR stays as the caller set it.
func TestAProgramAtAnotherPathHasItsOwnFolder(t *testing.T) {
	env := map[string]string{"HOME": t.TempDir(), "USERPROFILE": t.TempDir(), "XDG_RUNTIME_DIR": t.TempDir(), "LOCALAPPDATA": t.TempDir()}
	shared := hubDir(env)
	me := running(env) // the test program is no installed se
	if me.installed != "" || me.own == "" || filepath.Dir(me.own) != filepath.Join(shared, ownFolders) || env[hub.DirEnv] != me.own {
		t.Errorf("installed %q, own folder %q under %q", me.installed, me.own, env[hub.DirEnv])
	}
	if v, ok := me.outer(env)[hub.DirEnv]; ok {
		t.Errorf("a program that this one starts inherits the folder %q", v)
	}
	env[hub.DirEnv] = "given"
	if me = running(env); me.own != "" || env[hub.DirEnv] != "given" {
		t.Errorf("with SE_HUB_DIR: own folder %q, SE_HUB_DIR %q", me.own, env[hub.DirEnv])
	}
}

// The path of the installed program is the one that the plugin names; a file of another name beside it is another program.
func TestOneFile(t *testing.T) {
	se := filepath.FromSlash(sio.InstalledSE(map[string]string{"HOME": t.TempDir(), "USERPROFILE": t.TempDir()}))
	for _, x := range []struct {
		path string
		want bool
	}{{se, true}, {filepath.Join(filepath.Dir(se), "se-new"), false}, {filepath.Join(t.TempDir(), "se"), false}} {
		if got := oneFile(x.path, se); got != x.want {
			t.Errorf("%s: %v; want %v", x.path, got, x.want)
		}
	}
}
