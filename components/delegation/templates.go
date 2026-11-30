package delegation

import (
	"path/filepath"
	"strings"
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

// toTemplate is v as the template engine's values: each Obj an Object.
func toTemplate(v any) any {
	switch v := v.(type) {
	case *Obj:
		o := template.Object{}
		for _, k := range v.Keys() {
			o = append(o, template.Pair{Key: k, Value: toTemplate(v.Get(k))})
		}
		return o
	case []any:
		list := make([]any, len(v))
		for i, x := range v {
			list[i] = toTemplate(x)
		}
		return list
	}
	return v
}

// interfaceMessage is the message of interface template name with values, as interfaces.py `write`
// writes it: its line, or its lines for a snippet.
func interfaceMessage(se, name string, values *Obj) (string, error) {
	t, err := seTemplate(se, name)
	if err != nil {
		return "", err
	}
	if t.Message == "" {
		return "", refuse("interfaces: %s is no message; its template declares no message line", name)
	}
	text, err := template.RenderFields(t, toTemplate(values).(template.Object))
	if err != nil {
		return "", refuse("%v", err)
	}
	return strings.TrimSuffix(text, "\n"), nil
}
