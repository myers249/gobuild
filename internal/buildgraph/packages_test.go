package buildgraph

import (
	"testing"

	"gobuild/internal/analyzer"
)

func TestFromPackages(t *testing.T) {
	packages := []analyzer.Package{
		{
			ImportPath: "testproject/main",
			Imports: []string{
				"testproject/utils",
				"testproject/database",
				"fmt",
			},
		},
		{
			ImportPath: "testproject/utils",
			Imports:    []string{"testproject/common"},
		},
		{
			ImportPath: "testproject/database",
			Imports:    []string{"testproject/common"},
		},
		{
			ImportPath: "testproject/common",
			Imports:    []string{},
		},
		{
			ImportPath: "testproject/isolated",
			Imports:    []string{"os"},
		},
	}

	g := FromPackages(packages)

	for _, p := range packages {
		if _, ok := g.Neighbors(p.ImportPath); !ok {
			t.Errorf("missing vertex %q", p.ImportPath)
		}
	}

	tests := []struct {
		vertex string
		want   []string
	}{
		{"testproject/main", []string{
			"testproject/utils",
			"testproject/database",
		}},
		{"testproject/utils", []string{"testproject/common"}},
		{"testproject/database", []string{"testproject/common"}},
		{"testproject/common", []string{}},
		{"testproject/isolated", []string{}},
	}

	for _, tt := range tests {
		got, ok := g.Neighbors(tt.vertex)
		if !ok {
			t.Errorf("missing vertex %q", tt.vertex)
			continue
		}

		if len(got) != len(tt.want) {
			t.Errorf("Neighbors(%q) = %v, want %v", tt.vertex, got, tt.want)
			continue
		}

		gotSet := make(map[string]bool)
		for _, neighbor := range got {
			gotSet[neighbor] = true
		}

		for _, neighbor := range tt.want {
			if !gotSet[neighbor] {
				t.Errorf("Neighbors(%q) missing %q", tt.vertex, neighbor)
			}
		}
	}

	externalImports := []string{"fmt", "os"}

	for _, imp := range externalImports {
		if _, ok := g.Neighbors(imp); ok {
			t.Errorf("external import %q unexpectedly exists in graph", imp)
		}
	}

	if got, want := g.Size(), len(packages); got != want {
		t.Errorf("graph Size() = %d, want %d", got, want)
	}
}
