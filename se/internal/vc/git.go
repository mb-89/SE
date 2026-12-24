package vc

import sio "se/internal/io/port"

// Git is what this module asks of version control: sio.VersionControl of the package above port says what each answers. It names
// no more, so a new question to Git from elsewhere does not reach this module and who imports it.
type Git interface {
	Commit(message string, trailers sio.Trailers, paths []string) (string, error)
	CommitEmpty(message string, trailers sio.Trailers) (string, error)
	Init(branch string) error
	Log(ref string) ([]sio.Commit, error)
	Head(ref string) (sio.Commit, error)
	Tip(ref string) (id string, err error)
	Trailed(ref, key string) (cs []sio.Commit, from []string, err error)
	Search(ref, line string, most int) ([]sio.Commit, error)
	Show(ref, path string) ([]byte, error)
	Files(ref string) ([]string, error)
	Changed(base string) ([]string, error)
	Untracked() ([]string, error)
	Unmerged() ([]string, error)
	Unpushed(base, branch string) ([]string, error)
	Branch() (string, error)
	Tips() (map[string]string, error)
	DefaultBranch() (branch, remote string, err error)
	Cut() (string, error)
	Checkout(ref string) error
	CheckoutNew(branch string) error
	Merge(ref, message string, trailers sio.Trailers) (id string, conflicts []string, err error)
	Remotes() ([]sio.Remote, error)
	AddRemote(name, url string) error
	Fetch(remote, branch string) error
	PushWithLease(remote, branch, expect string) error
	Tag(name, message string) error
}
