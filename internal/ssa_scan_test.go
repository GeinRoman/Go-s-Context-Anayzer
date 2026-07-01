package internal

import (
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/buildssa"
)

func TestBuildContextGraphFromSSA(t *testing.T) {
	graph := buildGraphForPackage(t, "case1")

	counts := countNodesByKind(graph)
	if counts[ContextBackground] != 3 {
		t.Fatalf("background nodes = %d, want 3", counts[ContextBackground])
	}
	if counts[ContextTODO] != 1 {
		t.Fatalf("todo nodes = %d, want 1", counts[ContextTODO])
	}
	if counts[ContextWithCancel] != 1 {
		t.Fatalf("with cancel nodes = %d, want 1", counts[ContextWithCancel])
	}
}

func TestBuildContextGraphFromSSAWithParamsReturnsAndHTTP(t *testing.T) {
	graph := buildGraphForPackage(t, "case2")

	counts := countNodesByKind(graph)
	if counts[ContextParam] != 3 {
		t.Fatalf("param nodes = %d, want 3", counts[ContextParam])
	}
	if counts[ContextReturn] != 3 {
		t.Fatalf("return nodes = %d, want 3", counts[ContextReturn])
	}
	if counts[ContextMethodResult] != 1 {
		t.Fatalf("method result nodes = %d, want 1", counts[ContextMethodResult])
	}
	if counts[ContextTODO] != 1 {
		t.Fatalf("todo nodes = %d, want 1", counts[ContextTODO])
	}
	if counts[ContextWithValue] != 1 {
		t.Fatalf("with value nodes = %d, want 1", counts[ContextWithValue])
	}

	if !hasNodeSourceContaining(graph, ContextMethodResult, "Request).Context") {
		t.Fatal("missing method result node for http.Request.Context")
	}
}

func buildGraphForPackage(t *testing.T, pkg string) *ContextGraph {
	t.Helper()

	testdata, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}

	var graph *ContextGraph
	analyzer := &analysis.Analyzer{
		Name:     "contextgraphtest",
		Doc:      "tests context graph construction",
		Requires: []*analysis.Analyzer{buildssa.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			ssaResult := pass.ResultOf[buildssa.Analyzer].(*buildssa.SSA)
			graph = BuildContextGraph(pass, ssaResult)
			return nil, nil
		},
	}

	analysistest.Run(t, testdata, analyzer, pkg)
	if graph == nil {
		t.Fatal("graph was not built")
	}

	return graph
}

func countNodesByKind(graph *ContextGraph) map[ContextKind]int {
	counts := make(map[ContextKind]int)
	for _, node := range graph.Nodes {
		counts[node.Kind]++
	}
	return counts
}

func hasNodeSourceContaining(graph *ContextGraph, kind ContextKind, source string) bool {
	for _, node := range graph.Nodes {
		if node.Kind == kind && strings.Contains(node.Source, source) {
			return true
		}
	}
	return false
}
