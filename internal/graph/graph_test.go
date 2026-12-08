package graph

import (
	"reflect"
	"testing"
)

func TestNew(t *testing.T) {
	g := New[string]()

	if g == nil {
		t.Fatal("New() returned nil")
	}

	if g.adjacency == nil {
		t.Fatal("New() did not initialize adjacency map")
	}

	if len(g.adjacency) != 0 {
		t.Errorf("expected empty graph, got %d vertices", len(g.adjacency))
	}
}

func TestAddVertex(t *testing.T) {
	g := New[string]()

	g.AddVertex("A")

	if _, ok := g.adjacency["A"]; !ok {
		t.Fatal("AddVertex() did not add vertex A")
	}

	if len(g.adjacency["A"]) != 0 {
		t.Errorf("expected A to have no neighbors, got %v", g.adjacency["A"])
	}

	g.AddEdge("A", "B")
	g.AddVertex("A")

	if got := g.adjacency["A"]; !reflect.DeepEqual(got, []string{"B"}) {
		t.Errorf("expected A to retain neighbor B, got %v", got)
	}
}

func TestAddEdge(t *testing.T) {
	g := New[string]()

	g.AddEdge("A", "B")

	if _, ok := g.adjacency["A"]; !ok {
		t.Fatal("AddEdge() did not create source vertex A")
	}

	if _, ok := g.adjacency["B"]; !ok {
		t.Fatal("AddEdge() did not create destination vertex B")
	}

	if got := g.adjacency["A"]; !reflect.DeepEqual(got, []string{"B"}) {
		t.Errorf("expected A to have neighbor B, got %v", got)
	}

	g.AddEdge("A", "B")

	if got := g.adjacency["A"]; !reflect.DeepEqual(got, []string{"B"}) {
		t.Errorf("expected one edge from A to B, got %v", got)
	}

	if len(g.adjacency["B"]) != 0 {
		t.Errorf("expected no outgoing edges from B, got %v", g.adjacency["B"])
	}
}

func TestNeighbors(t *testing.T) {
	g := New[string]()

	g.AddEdge("A", "B")
	g.AddEdge("A", "C")

	got, ok := g.Neighbors("A")
	if !ok {
		t.Fatal("Neighbors() reported that vertex A does not exist")
	}

	expected := []string{"B", "C"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Neighbors(A) = %v, want %v", got, expected)
	}

	_, ok = g.Neighbors("D")
	if ok {
		t.Error("Neighbors() reported that nonexistent vertex D exists")
	}

	if _, exists := g.adjacency["D"]; exists {
		t.Error("Neighbors() unexpectedly added vertex D")
	}
}

func TestDFS(t *testing.T) {
	tests := []struct {
		name      string
		edges     [][2]string
		start     string
		want      []string
		wantError bool
	}{
		{
			name:  "simple path",
			edges: [][2]string{{"A", "B"}, {"B", "C"}},
			start: "A",
			want:  []string{"A", "B", "C"},
		},
		{
			name:  "branching graph",
			edges: [][2]string{{"A", "B"}, {"A", "C"}, {"B", "D"}, {"C", "E"}},
			start: "A",
			want:  []string{"A", "B", "C", "D", "E"},
		},
		{
			name:  "cycle",
			edges: [][2]string{{"A", "B"}, {"B", "C"}, {"C", "A"}},
			start: "A",
			want:  []string{"A", "B", "C"},
		},
		{
			name:  "multiple paths to same vertex",
			edges: [][2]string{{"A", "B"}, {"A", "C"}, {"B", "D"}, {"C", "D"}},
			start: "A",
			want:  []string{"A", "B", "C", "D"},
		},
		{
			name:  "disconnected vertices",
			edges: [][2]string{{"A", "B"}, {"C", "D"}},
			start: "A",
			want:  []string{"A", "B"},
		},
		{
			name:      "missing start vertex",
			edges:     [][2]string{{"A", "B"}},
			start:     "C",
			wantError: true,
		},
		{
			name:  "isolated vertex",
			start: "A",
			want:  []string{"A"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New[string]()

			for _, edge := range tt.edges {
				g.AddEdge(edge[0], edge[1])
			}

			if tt.name == "isolated vertex" {
				g.AddVertex(tt.start)
			}

			var got []string
			err := g.DFS(tt.start, func(v string) {
				got = append(got, v)
			})

			if tt.wantError {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got) != len(tt.want) {
				t.Fatalf("DFS visited %v; want %v", got, tt.want)
			}

			gotSet := make(map[string]bool)
			for _, v := range got {
				if gotSet[v] {
					t.Errorf("DFS visited %q more than once", v)
				}
				gotSet[v] = true
			}

			for _, v := range tt.want {
				if !gotSet[v] {
					t.Errorf("DFS did not visit %q", v)
				}
			}
		})
	}
}

func TestTopologicalSort(t *testing.T) {
	tests := []struct {
		name      string
		edges     [][2]string
		vertices  []string
		wantError bool
	}{
		{
			name:  "simple path",
			edges: [][2]string{{"A", "B"}, {"B", "C"}},
		},
		{
			name:  "branching DAG",
			edges: [][2]string{{"A", "B"}, {"A", "C"}, {"B", "D"}, {"C", "D"}},
		},
		{
			name:      "cycle",
			edges:     [][2]string{{"A", "B"}, {"B", "C"}, {"C", "A"}},
			wantError: true,
		},
		{
			name:      "self-loop",
			edges:     [][2]string{{"A", "A"}},
			wantError: true,
		},
		{
			name:     "empty graph",
			edges:    [][2]string{},
			vertices: []string{},
		},
		{
			name:     "isolated vertices",
			vertices: []string{"A", "B", "C"},
		},
		{
			name:  "disconnected DAGs",
			edges: [][2]string{{"A", "B"}, {"C", "D"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New[string]()

			for _, edge := range tt.edges {
				g.AddEdge(edge[0], edge[1])
			}

			for _, vertex := range tt.vertices {
				g.AddVertex(vertex)
			}

			got, err := g.TopologicalSort()

			if tt.wantError {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got) != g.Size() {
				t.Fatalf("got %d vertices, want %d", len(got), g.Size())
			}

			position := make(map[string]int)
			for i, vertex := range got {
				if _, exists := position[vertex]; exists {
					t.Fatalf("vertex %q appears more than once", vertex)
				}
				position[vertex] = i
			}

			for from, neighbors := range g.adjacency {
				for _, to := range neighbors {
					if position[from] >= position[to] {
						t.Errorf(
							"invalid ordering: %q must appear before %q; got %v",
							from, to, got,
						)
					}
				}
			}
		})
	}
}

func TestReverse(t *testing.T) {
	g := New[string]()

	g.AddEdge("A", "B")
	g.AddEdge("A", "C")
	g.AddEdge("B", "D")
	g.AddVertex("E")

	reversed := g.Reverse()

	tests := []struct {
		vertex string
		want   []string
	}{
		{"A", []string{}},
		{"B", []string{"A"}},
		{"C", []string{"A"}},
		{"D", []string{"B"}},
		{"E", []string{}},
	}

	for _, tt := range tests {
		got, ok := reversed.Neighbors(tt.vertex)
		if !ok {
			t.Errorf("reversed graph is missing vertex %q", tt.vertex)
			continue
		}

		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf(
				"Neighbors(%q) = %v, want %v",
				tt.vertex, got, tt.want,
			)
		}
	}

	originalTests := []struct {
		vertex string
		want   []string
	}{
		{"A", []string{"B", "C"}},
		{"B", []string{"D"}},
		{"C", []string{}},
		{"D", []string{}},
		{"E", []string{}},
	}

	for _, tt := range originalTests {
		got, ok := g.Neighbors(tt.vertex)
		if !ok {
			t.Errorf("original graph is missing vertex %q", tt.vertex)
			continue
		}

		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf(
				"Original graph Neighbors(%q) = %v, want %v",
				tt.vertex, got, tt.want,
			)
		}
	}
}
