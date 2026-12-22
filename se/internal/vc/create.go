package vc

import (
	"errors"

	sio "se/internal/io"
	gf "se/internal/io/forge"
	"se/internal/msg"
)

// Forge is the forge door as Create uses it: it makes the project's GitHub repository (VC1.4 N2).
type Forge interface {
	CreateRepo(name string) (gf.Repo, error)
}

// The IDs of the refusals of Create (DEC-U81, VC1.4 N7).
const (
	CreateExists      = "vc.create.exists"
	CreateNoToken     = "vc.create.no-token"
	CreateNameTaken   = "vc.create.name-taken"
	CreateLocalFailed = "vc.create.local-failed"
)

// The answers of GitHub that Create tells apart. Only a door may import net/http.
const (
	unauthorized  = 401
	unprocessable = 422
)

// newBranch and newRemote are the branch and the remote of a new project.
const (
	newBranch = "main"
	newRemote = "origin"
)

func refuseID(id, cause, expectation, remedy string) *msg.Refusal {
	r := refuse(cause, expectation, remedy)
	r.ID = id
	return r
}

// Create answers vc/write {op: init, name} (VC1.4): a private GitHub repository <owner>/<name> first, then a local
// repository on main with the remote origin. Nothing is pushed. A nil f means no GitHub token.
func Create(v sio.VersionControl, f Forge, name string) (*msg.Answer, error) {
	if name == "" {
		return nil, refuse("init names no project", "init makes the repository of the project name", "give the name")
	}
	if _, err := v.Branch(); err == nil {
		return nil, refuseID(CreateExists, "a Git repository exists here", "se new starts in a folder without Git",
			"run se new in an empty folder")
	}
	noToken := refuseID(CreateNoToken, "no GitHub token that may make a repository",
		"a token in GH_TOKEN or GITHUB_TOKEN that may make repositories", "set GH_TOKEN to a GitHub token, then run se new again")
	if f == nil {
		return nil, noToken
	}
	repo, err := f.CreateRepo(name)
	var e *gf.Error
	switch {
	case errors.As(err, &e) && e.Status == unauthorized:
		return nil, noToken
	case errors.As(err, &e) && e.Status == unprocessable:
		return nil, refuseID(CreateNameTaken, "GitHub has a repository named "+name+" or refuses the name ("+e.Message+")",
			"a name that is free on your GitHub account", "run se new again with another name")
	case err != nil:
		return nil, failed("init", err)
	}
	local := func(err error) error {
		return refuseID(CreateLocalFailed, "the GitHub repository "+repo.FullName+" exists, but the local repository failed: "+firstLine(err),
			"a local repository with the remote "+newRemote,
			"delete it on GitHub or run se new again in an empty folder with another name")
	}
	if err := v.Init(newBranch); err != nil {
		return nil, local(err)
	}
	if err := v.AddRemote(newRemote, repo.CloneURL); err != nil {
		return nil, local(err)
	}
	return &msg.Answer{Text: repo.FullName + " at " + repo.CloneURL + "; branch " + newBranch + "; remote " + newRemote}, nil
}
