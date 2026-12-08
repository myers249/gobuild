package graph

import (
	"fmt"
	"slices"
)

type Graph[T comparable] struct {
	adjacency map[T][]T
}

func New[T comparable]() *Graph[T] {
	return &Graph[T]{adjacency: make(map[T][]T)}
}

func (g *Graph[T]) AddVertex(v T) {
	if _, ok := g.adjacency[v]; !ok {
		g.adjacency[v] = []T{}
	}
}

func (g *Graph[T]) AddEdge(from, to T) {
	g.AddVertex(from)
	g.AddVertex(to)

	if slices.Contains(g.adjacency[from], to) {
		return
	}

	g.adjacency[from] = append(g.adjacency[from], to)
}

func (g *Graph[T]) Neighbors(v T) ([]T, bool) {
	neighbors, ok := g.adjacency[v]
	return neighbors, ok
}

func (g *Graph[T]) DFS(start T, visit func(T)) error {
	if _, ok := g.Neighbors(start); !ok {
		return fmt.Errorf("vertex %v not found", start)
	}
	stack := []T{start}
	visited := make(map[T]bool)
	for len(stack) > 0 {
		vertex := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if visited[vertex] {
			continue
		}
		visited[vertex] = true
		visit(vertex)
		neighbors, _ := g.Neighbors(vertex)
		for _, neighbor := range neighbors {
			stack = append(stack, neighbor)
		}
	}
	return nil
}

func (g *Graph[T]) Size() int {
	return len(g.adjacency)
}

func (g *Graph[T]) TopologicalSort() ([]T, error) {
	inDegree := make(map[T]int)

	for vertex := range g.adjacency {
		inDegree[vertex] = 0
	}

	for _, neighbors := range g.adjacency {
		for _, neighbor := range neighbors {
			inDegree[neighbor]++
		}
	}
	result := []T{}
	queue := []T{}
	for vertex, n := range inDegree {
		if n == 0 {
			queue = append(queue, vertex)
		}
	}
	for len(queue) > 0 {
		vertex := queue[0]
		queue = queue[1:]
		result = append(result, vertex)
		neighbors, _ := g.Neighbors(vertex)
		for _, neighbor := range neighbors {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}
	if len(result) < g.Size() {
		return nil, fmt.Errorf("Graph contains a cycle")
	}
	return result, nil
}

func (g *Graph[T]) Reverse() *Graph[T] {
	graph := New[T]()
	for from, to := range g.adjacency {
		graph.AddVertex(from)
		for _, neighbor := range to {
			graph.AddEdge(neighbor, from)
		}
	}
	return graph
}
