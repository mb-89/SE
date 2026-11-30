package template

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// SE#1988 requirement 1: every template carries a version, and the catalog refuses one without.

func TestTheCatalogRefusesATemplateWithoutAVersion(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", TemplatesFolder, "handover.md"))
	if err != nil {
		t.Fatal(err)
	}
	versionLine := regexp.MustCompile(`(?m)^version:.*\n`)
	if !versionLine.Match(data) {
		t.Fatal("handover.md carries no version line to take out")
	}
	for _, line := range []string{"", "version: one\n", "version: \"1.2\"\n"} {
		note := versionLine.ReplaceAllString(string(data), line)
		_, err := loadFixture(map[string]string{"handover.md": note})
		if err == nil || !strings.Contains(err.Error(), "write the template's semantic version") {
			t.Fatalf("%q: %v", line, err)
		}
	}
}

func TestEveryTemplateOfSEsCatalogCarriesAVersion(t *testing.T) {
	files, err := folderFiles(filepath.Join("..", "..", TemplatesFolder))
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := Load(Layer{SERepository, files, func(name string) string { return path.Join(TemplatesFolder, name) }})
	if err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(filepath.Join("..", "..", TemplatesFolder))
	notes := 0
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), templateSuffix) {
			notes++
		}
	}
	if len(catalog) < notes {
		t.Fatalf("%d templates load of %d notes", len(catalog), notes)
	}
	for name, tmpl := range catalog {
		if !semver.MatchString(tmpl.Version) && !manifestVersion.MatchString(tmpl.Version) {
			t.Fatalf("%s carries no version: %q", name, tmpl.Version)
		}
	}
}
