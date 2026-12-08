package planner

import (
	"fmt"

	"gobuild/internal/analyzer"
	"gobuild/internal/cache"
	"gobuild/internal/buildgraph"
)

func BuildOrder(packages []analyzer.Package) ([]string, error) {
	graph := buildgraph.FromPackages(packages)
	return graph.Reverse().TopologicalSort()
}

func IncrementalBuildOrder(packages []analyzer.Package, store *cache.Store) ([]string, error) {
	dirty := make(map[string]bool)

	for _, p := range packages {
		hash, err := cache.HashFiles(p.Dir, p.GoFiles)
		if err != nil {
			return nil, fmt.Errorf("hashing package %s: %w", p.ImportPath, err)
		}

		oldHash, exists := store.Get(p.ImportPath)
		if !exists || oldHash != hash {
			dirty[p.ImportPath] = true
		}
	}

	dependencies := buildgraph.FromPackages(packages).Reverse()

	queue := make([]string, 0, len(dirty))
	for path := range dirty {
		queue = append(queue, path)
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		neighbors, _ := dependencies.Neighbors(current)

		for _, dependent := range neighbors {
			if !dirty[dependent] {
				dirty[dependent] = true
				queue = append(queue, dependent)
			}
		}
	}

	order, err := BuildOrder(packages)
	if err != nil {
		return nil, err
	}

	result := make([]string, 0, len(dirty))
	for _, path := range order {
		if dirty[path] {
			result = append(result, path)
		}
	}

	return result, nil
}
