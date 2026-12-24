package io_test

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"se/internal/io/doorset"
	"se/internal/io/vcport"
)

// products are names of products that stand behind a door. A door, and a field of IO that holds one, is named by
// its role, never by its product (DEC-U67): the product name appears only inside the real adapter.
var products = []string{"git", "github", "gitlab", "codeberg", "claude", "copilot", "anthropic", "openai", "winget", "apt"}

func isProduct(name string) bool {
	n := strings.ToLower(name)
	for _, p := range products {
		if n == p || strings.HasPrefix(n, p+"-") || strings.HasPrefix(n, p+"_") {
			return true
		}
	}
	return false
}

// TestDoorsNamedByRole: no door folder under internal/io has a product's name, and the version control door and
// the forge door are there by their role names.
func TestDoorsNamedByRole(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	doors := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() {
			doors[e.Name()] = true
			if isProduct(e.Name()) {
				t.Errorf("door internal/io/%s is named by a product: name it by its role (DEC-U67)", e.Name())
			}
		}
	}
	for _, want := range []string{"vcs", "forge"} {
		if !doors[want] {
			t.Errorf("no door internal/io/%s", want)
		}
	}
}

// TestIOFieldsNamedByRole: no field of IO has a product's name; the version control port is IO.VCS.
func TestIOFieldsNamedByRole(t *testing.T) {
	ty := reflect.TypeOf(doorset.IO{})
	for i := range ty.NumField() {
		if f := ty.Field(i); isProduct(f.Name) {
			t.Errorf("field IO.%s is named by a product: name it by its role (DEC-U67)", f.Name)
		}
	}
	if f, ok := ty.FieldByName("VCS"); !ok || f.Type != reflect.TypeOf((*vcport.VersionControl)(nil)).Elem() {
		t.Errorf("IO has no field VCS of type VersionControl")
	}
}
