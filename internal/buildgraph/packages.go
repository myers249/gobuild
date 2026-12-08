package buildgraph

import (
	"gobuild/internal/analyzer"
	"gobuild/internal/graph"
)

func FromPackages(packages []analyzer.Package) *graph.Graph[string] {
	graph := graph.New[string]()
	packagePaths := make(map[string]struct{})

	for _, p := range packages {
		packagePaths[p.ImportPath] = struct{}{}
		graph.AddVertex(p.ImportPath)
	}
	for _, p := range packages {
		for _, imp := range p.Imports {
			if _, ok := packagePaths[imp]; ok {
				graph.AddEdge(p.ImportPath, imp)
			}
		}
	}
	return graph
}
