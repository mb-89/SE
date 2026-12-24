package sedoc

import "strings"

// ModuleName is the module's own name, the element of its module.yaml (MOD1.8). Its packages open their hub port by it
// and write as it; no other package names it.
const ModuleName = "sedoc"

// The names of the requests that the package part answers.
const (
	CreateName = "doc/create"
	PatchName  = "doc/patch"
	GetName    = "doc/get"
	RenderName = "doc/render"
	TrustName  = "doc/trust"
)

const (
	// ProjectSet is the name of the project's own set, as the module of its templates. No component has the name.
	ProjectSet = "project"
	// ItemDir is where se-std has the templates of items.
	ItemDir = "item"
)

// SplitRef splits a template reference into module, path and version; a bare name is a template of se-std.
func SplitRef(ref string) (mod, name, version string) {
	ref, version, _ = strings.Cut(ref, "@")
	mod, name, ok := strings.Cut(ref, "/")
	if !ok {
		return Module, ref, version
	}
	return mod, name, version
}

// ItemName gives the bare name of the template that an item names, such as requirement for requirement@708ee71f and for
// se-std/item/requirement@1.0.0; false for a template of a document.
func ItemName(ref string) (string, bool) {
	name, _, _ := strings.Cut(strings.TrimSpace(ref), "@")
	name = strings.ToLower(strings.TrimSpace(name))
	if name == Module+"/"+ItemDir {
		return ItemDir, true
	}
	for _, set := range []string{Module + "/" + ItemDir + "/", ProjectSet + "/"} {
		name = strings.TrimPrefix(name, set)
	}
	return name, name != "" && !strings.Contains(name, "/")
}
