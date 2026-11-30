package delegation

import (
	"path/filepath"
	"sync"

	"se/components/template"
)

// SE's templates, which the commands write their messages through and check their filings against:
// SE's checkout's templates/ folder, read through the Go template engine.

var (
	seCatalogs   = map[string]template.Catalog{}
	seCatalogsMu sync.Mutex
)

// seTemplates is the catalog of SE's own templates in the checkout se.
func seTemplates(se string) (template.Catalog, error) {
	seCatalogsMu.Lock()
	defer seCatalogsMu.Unlock()
	if c, ok := seCatalogs[se]; ok {
		return c, nil
	}
	if se == "" {
		return nil, refuse("issues: SE's checkout is not known; pass --se <SE's checkout>")
	}
	c, err := template.LoadFolder(filepath.Join(se, template.TemplatesFolder), template.SERepository)
	if err != nil {
		return nil, refuse("%v", err)
	}
	seCatalogs[se] = c
	return c, nil
}

// seTemplate is SE's template name.
func seTemplate(se, name string) (*template.Template, error) {
	c, err := seTemplates(se)
	if err != nil {
		return nil, err
	}
	t, ok := c[name]
	if !ok {
		return nil, refuse("templates: no template %s in %s", name, filepath.Join(se, template.TemplatesFolder))
	}
	return t, nil
}

// interfaceMessage is the message of interface template name with values, as interfaces.py `write`
// writes it from the schema generated beside SE's scripts: its line, or its lines for a snippet.
func interfaceMessage(se, name string, values *Obj) (string, error) {
	data, err := generatedInterface(se, name)
	if err != nil {
		return "", err
	}
	return writeMessage(data, name, values)
}
