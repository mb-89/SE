package template

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"kern/v4/index"
)

// Name is the component's name, which the wiring's instances name.
const Name = "template"

// The named JSON shapes of the verbs' requests and answers, so a component in another language asks
// them as a Go one does.
const (
	FillShape     = "template.fill"
	FilledShape   = "template.filled"
	CheckShape    = "template.check"
	CheckedShape  = "template.checked"
	AcceptShape   = "template.accept"
	AcceptedShape = "template.accepted"
)

// FillRequest is what the verb fill asks: the template, the agent's field values or, in their place,
// the whole document it wrote (Body), the raw input they come from and, where the template has one,
// the title.
type FillRequest struct {
	Template string  `json:"template"`
	Fields   Object  `json:"fields"`
	Body     *string `json:"body,omitempty"`
	Raw      string  `json:"raw"`
	Title    *string `json:"title,omitempty"`
}

// CheckRequest is what the verb check asks: a text and its title, against the template named, or,
// without one, the template Select takes for the action.
type CheckRequest struct {
	Template string   `json:"template,omitempty"`
	Action   string   `json:"action,omitempty"`
	Body     string   `json:"body"`
	Title    *string  `json:"title,omitempty"`
	Labels   []string `json:"labels,omitempty"`
	Nested   []string `json:"nested,omitempty"`
	// Recorded, with a named template: the text as the filer gave it, where it is another than the
	// body; its recorded version is checked against the template's first (rule version), as a
	// filing checks the text it rendered again (work_tickets.py `template_findings`).
	Recorded *string `json:"recorded,omitempty"`
	// BareScripts false: a bare `scripts/…` path may be the repository's own, so the rule dangling
	// reads only `<se>/scripts/…` (an issue of another repository than SE's); true where unset.
	BareScripts *bool `json:"bare_scripts,omitempty"`
}

// AcceptRequest is what the verb accept asks: the value a target was handed, and the template it
// requires, or the path of the file it writes, whose claiming template is then required.
type AcceptRequest struct {
	Target   string `json:"target"`
	Template string `json:"template,omitempty"`
	Path     string `json:"path,omitempty"`
	Filled   any    `json:"filled"`
}

// Accepted is what the verb accept answers: the filled template's template, version, title and
// document, which the target writes as they stand; Free where the path is one no template claims,
// so the target takes the write as it is.
type Accepted struct {
	Free     bool    `json:"free"`
	Template string  `json:"template,omitempty"`
	Version  string  `json:"version,omitempty"`
	Title    *string `json:"title,omitempty"`
	Document string  `json:"document,omitempty"`
}

func acceptVerb(_ context.Context, req AcceptRequest) (Accepted, error) {
	target := req.Target
	if target == "" {
		target = "the target"
	}
	required := req.Template
	if req.Path != "" {
		templates, err := catalog()
		if err != nil {
			return Accepted{}, err
		}
		path := strings.Trim(strings.ReplaceAll(req.Path, "\\", "/"), "/")
		var claiming []string
		for _, name := range sortedKeys(templates) {
			if templates[name].IsFile() && templates[name].Claims(path) {
				claiming = append(claiming, name)
			}
		}
		if len(claiming) == 0 {
			return Accepted{Free: true}, nil
		}
		f, err := Accept(target+" of "+path, strings.Join(claiming, " or "), req.Filled)
		if err == nil && !in(f.Template(), claiming) {
			err = fail("%s of %s takes a filled template of %s, not one of %s: fill it with the template component's fill", target, path, strings.Join(claiming, " or "), f.Template())
		}
		if err != nil {
			return Accepted{}, err
		}
		return accepted(f), nil
	}
	f, err := Accept(target, required, req.Filled)
	if err != nil {
		return Accepted{}, err
	}
	return accepted(f), nil
}

func accepted(f Filled) Accepted {
	a := Accepted{Template: f.Template(), Version: f.Version(), Document: f.Document()}
	if title, ok := f.Title(); ok {
		a.Title = &title
	}
	return a
}

// Checked is what the verb check answers: the template it checked against ("" where the text is
// free), whether something refuses, and every finding.
type Checked struct {
	Template string    `json:"template"`
	Refused  bool      `json:"refused"`
	Findings []Finding `json:"findings"`
}

type state struct {
	mu         sync.Mutex
	root       string
	repository string
	se         string
	tree       bool   // the checkout's own templates from its working tree, not origin's branch
	at         string // the checkout's own templates as they stood at this commit
	templates  string // the folder --templates named, read in place of every catalog; "" for none
}

var s = state{root: ".", repository: SERepository}

// seCheckout is SE's checkout, whose scripts name SE's commands (rule dangling), whose templates
// are the last layer of an application's catalog and whose pull request template a project
// without its own follows: the instance's `se`, else SEFor the root it serves.
func seCheckout() string {
	s.mu.Lock()
	root, se := s.root, s.se
	s.mu.Unlock()
	if se != "" {
		return se
	}
	absolute, _ := filepath.Abs(root)
	return SEFor(absolute)
}

// catalog reads the templates a name resolves to for the checkout the instance serves
// (CatalogAt): its own templates/ at origin's integration branch, else
// its working tree's, marked with the instance's repository; then each template repository its
// se.toml lists; then SE's. It reads them at each call, so a template that changed counts at once.
// A folder --templates named is read in its place. An instance configured with no repository serves
// SE's where its root is SE's checkout, else a project's.
func catalog() (Catalog, error) {
	s.mu.Lock()
	root, repository, templates := s.root, s.repository, s.templates
	s.mu.Unlock()
	if templates != "" {
		return LoadFolder(templates, ProjectRepository)
	}
	se := seCheckout()
	if repository == "" {
		repository = servedRepository(root, se)
	}
	return CatalogAt(root, repository, se)
}

// servedRepository is the repository the templates of the checkout at root are marked with beside
// SE's folder se: SE's own where root is se, else a project's.
func servedRepository(root, se string) string {
	if samePath(root, se) {
		return SERepository
	}
	return ProjectRepository
}

// LoadFolder loads the template notes and the term list of one folder, marked with repository.
func LoadFolder(folder, repository string) (Catalog, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, fail("templates: %s does not exist; run from an SE checkout", folder)
	}
	files := map[string]string{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !templateFile(name) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(folder, name))
		if err != nil {
			return nil, err
		}
		files[name] = normalizeNewlines(string(data))
	}
	return Load(Layer{repository, files, func(name string) string { return TemplatesFolder + "/" + name }})
}

func named(templates Catalog, name string) (*Template, error) {
	t, ok := templates[name]
	if !ok {
		return nil, fail("templates: no template %s; the templates are %s", name, joinStrings(sortedKeys(templates)))
	}
	return t, nil
}

// fillVerb is the verb fill: the one place a Filled is made.
func fillVerb(_ context.Context, req FillRequest) (Filled, error) {
	templates, err := catalog()
	if err != nil {
		return Filled{}, err
	}
	t, err := named(templates, req.Template)
	if err != nil {
		return Filled{}, err
	}
	if req.Body != nil {
		if len(req.Fields) > 0 {
			return Filled{}, fail("templates: fill %s from its fields or from a body, not both", t.Name)
		}
		return FillBody(t, *req.Body, req.Raw, req.Title)
	}
	fields := req.Fields
	if fields == nil {
		fields = Object{}
	}
	return Fill(t, fields, req.Raw, req.Title, "")
}

func checkVerb(_ context.Context, req CheckRequest) (Checked, error) {
	templates, err := catalog()
	if err != nil {
		return Checked{}, err
	}
	var t *Template
	var found []Finding
	switch {
	case req.Template != "" && req.Action != "":
		return Checked{}, fail("templates check: give a template or an action, not both")
	case req.Template != "":
		if t, err = named(templates, req.Template); err != nil {
			return Checked{}, err
		}
		if t, err = nestedOf(t, req.Nested); err != nil {
			return Checked{}, err
		}
		doc := Parse(t, req.Body, req.Title)
		doc.foreignScripts = req.BareScripts != nil && !*req.BareScripts
		if req.Recorded != nil {
			read := t
			if doc.inputs != nil {
				read = doc.inputs
			}
			recorded := Parse(read, *req.Recorded, req.Title)
			if recorded.err != nil {
				return Checked{}, recorded.err
			}
			if !read.IsAdapter() {
				found = provenance(read, recorded)
			}
		}
		checked, err := CheckText(t, doc, nil)
		if err != nil {
			return Checked{}, err
		}
		found = append(found, checked...)
	case req.Action != "":
		if t, found, err = Verdict(templates, req.Action, req.Body, req.Title, Where{Labels: req.Labels}); err != nil {
			return Checked{}, err
		}
	default:
		return Checked{}, fail("templates check: give the template, or the action whose template checks the text")
	}
	answer := Checked{Refused: Refused(found), Findings: found}
	if answer.Findings == nil {
		answer.Findings = []Finding{}
	}
	if t != nil {
		answer.Template = t.Name
	}
	return answer, nil
}

// Component is the component a binary carries: SE's template engine, whose verb fill makes the
// filled templates every templated target takes (docs/templating.md "Templates", components/README.md).
var Component = index.Declare(Name, "SE's template engine in Go: fill makes a filled template, the one value a templated target takes, after checking it; check gives a text's findings.",
	index.IO(),
	index.Config("root", ".", "The checkout whose templates/ the engine reads; a detached core runs in its root."),
	index.Config("repository", "", "The repository its templates' marker names: se for SE's own, project for an application's; empty: se where the root is SE's checkout, else project."),
	index.Config("se", "", "SE's checkout, whose scripts name SE's commands and whose templates an application's resolve last; empty: the root where it is SE's checkout, else the se that runs (its SE_ROOT, else the home the core was served from)."),
	index.JSONVerb("fill", "Fills a template from the agent's fields (or the whole document it wrote) and the raw input, corrects what cannot change its meaning, checks the document, and answers the filled template, the one value a templated target takes; a fill something refuses answers every finding and makes nothing.", FillShape, FilledShape, fillVerb),
	index.JSONVerb("accept", "The gate of a templated target in another component or language: answers the document and title of the filled template it was handed, of the template required or of the one that claims the path, and refuses free text, a body or fields, naming the template to fill; a path no template claims is free.", AcceptShape, AcceptedShape, acceptVerb),
	index.JSONVerb("check", "Checks a text against its template, named or selected by its action, as SE's filing commands would: every finding, and whether one refuses.", CheckShape, CheckedShape, checkVerb),
	index.Inlet(func(_ string, read index.Reader, _ index.Commit) error {
		root, _ := read(index.ConfigPrefix + "root").(string)
		repository, _ := read(index.ConfigPrefix + "repository").(string)
		se, _ := read(index.ConfigPrefix + "se").(string)
		s.mu.Lock()
		s.root, s.repository, s.se, s.templates = root, repository, se, ""
		s.mu.Unlock()
		return nil // the templates are read at each call: a checkout without templates/ still starts
	}),
)

func init() {
	index.Register(Component)
	index.Register(TemplatesComponent)
}
