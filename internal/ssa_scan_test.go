package internal

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/buildssa"
)

func TestBuildContextGraphFromSSA(t *testing.T) {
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

	analysistest.Run(t, testdata, analyzer, "case1")
	if graph == nil {
		t.Fatal("graph was not built")
	}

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

func countNodesByKind(graph *ContextGraph) map[ContextKind]int {
	counts := make(map[ContextKind]int)
	for _, node := range graph.Nodes {
		counts[node.Kind]++
	}
	return counts
}
