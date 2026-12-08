package planner

import (
	"testing"

	"gobuild/internal/analyzer"
)

func TestBuildOrder(t *testing.T) {
	packages := []analyzer.Package{
		{
			ImportPath: "main",
			Imports:    []string{"utils", "database"},
		},
		{
			ImportPath: "utils",
			Imports:    []string{"config"},
		},
		{
			ImportPath: "database",
			Imports:    []string{"config"},
		},
		{
			ImportPath: "config",
		},
		{
			ImportPath: "independent",
		},
	}

	order, err := BuildOrder(packages)
	if err != nil {
		t.Fatalf("BuildOrder returned unexpected error: %v", err)
	}

	positions := make(map[string]int)
	for i, path := range order {
		positions[path] = i
	}

	if len(order) != len(packages) {
		t.Fatalf("expected %d packages, got %d", len(packages), len(order))
	}

	for _, p := range packages {
		if _, ok := positions[p.ImportPath]; !ok {
			t.Errorf("package %q missing from build order", p.ImportPath)
		}

		for _, dep := range p.Imports {
			if depPos, ok := positions[dep]; ok {
				if depPos >= positions[p.ImportPath] {
					t.Errorf(
						"dependency %q should appear before dependent %q",
						dep,
						p.ImportPath,
					)
				}
			}
		}
	}
}

func TestBuildOrderCycle(t *testing.T) {
	packages := []analyzer.Package{
		{
			ImportPath: "a",
			Imports:    []string{"b"},
		},
		{
			ImportPath: "b",
			Imports:    []string{"a"},
		},
	}

	_, err := BuildOrder(packages)
	if err == nil {
		t.Fatal("expected error for cyclic dependencies, got nil")
	}
}

func TestBuildOrderEmpty(t *testing.T) {
	order, err := BuildOrder(nil)
	if err != nil {
		t.Fatalf("BuildOrder returned unexpected error: %v", err)
	}

	if len(order) != 0 {
		t.Fatalf("expected empty build order, got %v", order)
	}
}
