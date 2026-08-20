//go:build cgo

package doctor

import (
	"reflect"
	"testing"
)

func TestNodesOnDependencyCycles(t *testing.T) {
	tests := []struct {
		name  string
		edges map[string][]string
		want  []string
	}{
		{
			name:  "empty graph",
			edges: map[string][]string{},
			want:  nil,
		},
		{
			name: "acyclic chain and diamond",
			edges: map[string][]string{
				"a": {"b"},
				"b": {"c", "d"},
				"c": {"e"},
				"d": {"e"},
			},
			want: nil,
		},
		{
			name: "two-node cycle",
			edges: map[string][]string{
				"a": {"b"},
				"b": {"a"},
			},
			want: []string{"a", "b"},
		},
		{
			name: "self-loop",
			edges: map[string][]string{
				"a": {"a"},
				"b": {"a"},
			},
			want: []string{"a"},
		},
		{
			name: "cycle with acyclic feeders and drains",
			edges: map[string][]string{
				"in":  {"x"},          // feeds the cycle, not on it
				"x":   {"y"},
				"y":   {"z"},
				"z":   {"x", "out"},   // cycle x→y→z→x, plus drain edge
				"out": {"sink"},       // reachable from the cycle, not on it
			},
			want: []string{"x", "y", "z"},
		},
		{
			name: "two disjoint cycles",
			edges: map[string][]string{
				"a": {"b"},
				"b": {"a"},
				"p": {"q"},
				"q": {"r"},
				"r": {"p"},
			},
			want: []string{"a", "b", "p", "q", "r"},
		},
		{
			name: "edge to node with no outgoing edges",
			edges: map[string][]string{
				"a": {"missing"},
			},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := nodesOnDependencyCycles(tt.edges)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("nodesOnDependencyCycles = %v, want %v", got, tt.want)
			}
		})
	}
}
