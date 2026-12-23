package main

import (
	"testing"

	"se/internal/hub"
	"se/internal/io/statedir"
)

// HUB1.10: a program that is not at the path of the installed SE works in a runtime folder of its own, and the programs
// that it starts find theirs by themselves. SE_HUB_DIR stays as the caller set it.
func TestAProgramAtAnotherPathHasItsOwnFolder(t *testing.T) {
	env := map[string]string{"HOME": t.TempDir(), "USERPROFILE": t.TempDir(), "XDG_RUNTIME_DIR": t.TempDir(), "LOCALAPPDATA": t.TempDir()}
	shared := hubDir(env)
	me := running(env) // the test program is no installed se
	if me.installed != "" || me.own == "" || me.own != statedir.Own(shared, me.path) || env[hub.DirEnv] != me.own {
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
