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
	if counts[ContextCallResult] != 2 {
		t.Fatalf("call result nodes = %d, want 2", counts[ContextCallResult])
	}
	if counts[ContextTODO] != 1 {
		t.Fatalf("todo nodes = %d, want 1", counts[ContextTODO])
	}
	if counts[ContextWithValue] != 1 {
		t.Fatalf("with value nodes = %d, want 1", counts[ContextWithValue])
	}

	if !hasNodeSourceContaining(graph, ContextCallResult, "Request).Context") {
		t.Fatal("missing method result node for http.Request.Context")
	}
	if !hasNodeSourceContaining(graph, ContextCallResult, "case2.makeContext") {
		t.Fatal("missing call result node for case2.makeContext")
	}

	handler := graph.FunctionByName("case2.handler")
	if len(handler.Calls) != 3 {
		t.Fatalf("handler calls = %#v, want 3", handler.Calls)
	}
	if !hasCall(handler.Calls, ContextMethodCall, "Request).Context", 0, 1) {
		t.Fatalf("missing method call result for Request.Context: %#v", handler.Calls)
	}
	if !hasCall(handler.Calls, ContextStaticCall, "case2.passContext", 1, 0) {
		t.Fatalf("missing static context argument call to passContext: %#v", handler.Calls)
	}
	if !hasCall(handler.Calls, ContextStaticCall, "case2.makeContext", 1, 1) {
		t.Fatalf("missing static context argument/result call to makeContext: %#v", handler.Calls)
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

func hasCall(calls []ContextCall, kind ContextCallKind, callee string, contextArgCount int, resultCount int) bool {
	for _, call := range calls {
		if call.Kind != kind || !strings.Contains(call.CalleeFunc.String(), callee) {
			continue
		}
		if countNonZeroNodes(call.Args) == contextArgCount && len(call.Results) == resultCount {
			return true
		}
	}
	return false
}

func countNonZeroNodes(ids map[int]NodeID) int {
	count := 0
	for _, id := range ids {
		if id != NoNode {
			count++
		}
	}
	return count
}
