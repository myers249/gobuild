package analyzer

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestDiscover(t *testing.T) {
	root := t.TempDir()

	files := map[string]string{
		"go.mod": `module testproject

go 1.27
`,
		"main.go": `package main

import "testproject/beta"

func main() {
	beta.Run()
}
`,
		"alpha/alpha.go": `package alpha

func Value() string {
	return "hello"
}
`,
		"beta/beta.go": `package beta

import "testproject/alpha"

func Run() string {
	return alpha.Value()
}
`,
	}

	for name, content := range files {
		path := filepath.Join(root, name)

		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("creating directory for %s: %v", name, err)
		}

		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}

	packages, err := Discover(root)
	if err != nil {
		t.Fatalf("Discover() returned an error: %v", err)
	}

	if len(packages) != 3 {
		t.Fatalf("expected 3 packages, got %d", len(packages))
	}

	got := make(map[string][]string)

	for _, pkg := range packages {
		got[pkg.ImportPath] = pkg.Imports
	}

	expected := map[string][]string{
		"testproject":       {"testproject/beta"},
		"testproject/beta":  {"testproject/alpha"},
		"testproject/alpha": nil,
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("unexpected package dependencies:\ngot:  %#v\nwant: %#v", got, expected)
	}

	for _, pkg := range packages {
		if len(pkg.GoFiles) == 0 {
			t.Errorf("package %s has no GoFiles", pkg.ImportPath)
		}
	}
}

func sortPackages(packages []Package) {
	sort.Slice(packages, func(i, j int) bool {
		return packages[i].ImportPath < packages[j].ImportPath
	})
}
