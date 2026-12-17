package pagespike

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
)

//go:embed page.html.tmpl
var pageText string

var pageTmpl = template.Must(template.New("page").Parse(pageText))

// Field is one field of the page's item, with its first value.
type Field struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Value string `json:"value"`
}

// Data is the content block of a page (SP5 B2): the page reads it and never writes it.
type Data struct {
	Note   string  `json:"note"`
	Title  string  `json:"title"`
	Live   string  `json:"live"`
	Fields []Field `json:"fields"`
}

// Sample is an item with n fields: title, owner, then field-03 and so on.
func Sample(n int) Data {
	d := Data{Note: "WP-12", Title: "Work package WP-12"}
	for i := 1; i <= n; i++ {
		f := Field{Name: fmt.Sprintf("field-%02d", i), Label: fmt.Sprintf("Field %d", i), Value: fmt.Sprintf("value %d", i)}
		switch i {
		case 1:
			f = Field{Name: "title", Label: "Title", Value: "Save-in-place spike"}
		case 2:
			f = Field{Name: "owner", Label: "Owner", Value: "nobody"}
		}
		d.Fields = append(d.Fields, f)
	}
	return d
}

// emptyIsland is the island of a new page, as obs-html writes it.
var emptyIsland = Island{Version: Version, Files: []json.RawMessage{}, Comments: []Comment{}, Decisions: []Decision{}}

// Render makes the self-contained page: content block, empty island, style and script inline.
// json.Marshal escapes &, < and > as &, < and >, as the old escapeJson does.
func Render(d Data, live string) ([]byte, error) {
	d.Live = live
	data, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	island, err := json.Marshal(emptyIsland)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	err = pageTmpl.Execute(&b, map[string]any{
		"Title":  d.Title,
		"Data":   template.JS(data),
		"Island": template.JS(island),
	})
	return b.Bytes(), err
}
