package osdoor_test

import (
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"se/internal/io/files"
)

// The hub's folder is the user's own also below a folder that everybody opens: each file in it has an access list for the
// user, the system and the administrators, and for nobody else. A file of a module that is not private has everybody.
// The test of the files door is here, as only this package has tests of one system.
func TestFilesDoorClosesAPrivateFolder(t *testing.T) {
	open := t.TempDir()
	everybody, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;WD)")
	if err != nil {
		t.Fatal(err)
	}
	list, _, err := everybody.DACL()
	if err == nil {
		err = windows.SetNamedSecurityInfo(open, windows.SE_FILE_OBJECT,
			windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, list, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	me, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	// who gives the users that the access list of the file names, each once.
	who := func(p string) map[string]bool {
		sd, err := windows.GetNamedSecurityInfo(p, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, one := range strings.Split(sd.String(), "(")[1:] {
			f := strings.Split(strings.TrimSuffix(one, ")"), ";")
			out[f[len(f)-1]] = true
		}
		return out
	}
	owners := map[string]string{"run/hub.json": "hub", "run/sub/a": "hub", "run/lock": "hub"}
	shared := files.Real{Root: open, Rules: files.Rules{Owners: map[string]string{"shared.json": "hub"}}}
	if err := shared.Write("shared.json", []byte("{}"), "hub"); err != nil {
		t.Fatal(err)
	}
	if got := who(filepath.Join(open, "shared.json")); !got["WD"] {
		t.Fatalf("the folder is open to everybody, and a file in it only to %v: this test proves nothing", got)
	}
	f := files.Private(open, owners)
	if err := f.Write("run/hub.json", []byte("{}"), "hub"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Head("run/lock", "one", "hub"); err != nil {
		t.Fatal(err)
	}
	if err := f.Write("run/sub/a", []byte("{}"), "hub"); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"run", "run/hub.json", "run/lock", "run/sub", "run/sub/a"} {
		got := who(filepath.Join(open, p))
		delete(got, "SY")
		delete(got, "BA")
		// The text has a short name for some users, such as LA for the built-in administrator.
		if len(got) != 1 || got["WD"] || !got[me.User.Sid.String()] && !got["LA"] {
			t.Errorf("%s is open to %v; want this user alone, %s", p, got, me.User.Sid)
		}
	}
}
