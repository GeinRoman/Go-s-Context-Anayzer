package internal

import (
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/buildssa"
)

func TestBuildContextGraphAndConnectContextFunctionsCase1(t *testing.T) {
	graph := buildConnectedGraphForPackage(t, "case1")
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

func TestBuildContextGraphAndConnectContextFunctionsCase2(t *testing.T) {
	graph := buildConnectedGraphForPackage(t, "case2")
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

	assertCase2IntegratedConnections(t, graph)
}

func buildConnectedGraphForPackage(t *testing.T, pkg string) *ContextGraph {
	t.Helper()

	testdata, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}

	var graph *ContextGraph
	analyzer := &analysis.Analyzer{
		Name:     "contextgraphintegrationtest",
		Doc:      "tests context graph construction and function connection",
		Requires: []*analysis.Analyzer{buildssa.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			ssa := pass.ResultOf[buildssa.Analyzer].(*buildssa.SSA)
			graph = BuildContextGraph(pass, ssa)
			ConnectContextFunctions(graph)
			return nil, nil
		},
	}

	analysistest.Run(t, testdata, analyzer, pkg)
	if graph == nil {
		t.Fatal("graph was not built")
	}

	return graph
}

func assertCase2IntegratedConnections(t *testing.T, graph *ContextGraph) {
	t.Helper()

	requestContext := findNodeSourceContaining(graph, ContextCallResult, "Request).Context")
	if requestContext == nil {
		t.Fatal("missing request context node")
	}

	passContextParam, _ := graph.Node(graph.Function("case2.passContext").Params[0])
	if passContextParam == nil || passContextParam.ParentID != requestContext.ID {
		t.Fatalf("passContext param parent = %#v, want request context node %d", passContextParam, requestContext.ID)
	}

	makeContextParam, _ := graph.Node(graph.Function("case2.makeContext").Params[0])
	if makeContextParam == nil || makeContextParam.ParentID != requestContext.ID {
		t.Fatalf("makeContext param parent = %#v, want request context node %d", makeContextParam, requestContext.ID)
	}

	makeContextReturn, _ := graph.Node(graph.Function("case2.makeContext").Returns[0])
	makeContextResult := findNodeSourceContaining(graph, ContextCallResult, "case2.makeContext")
	if makeContextResult == nil {
		t.Fatal("missing makeContext result node")
	}
	if makeContextReturn == nil || makeContextResult.ParentID != makeContextReturn.ID {
		t.Fatalf("makeContext result parent = %d, want return node %d", makeContextResult.ParentID, makeContextReturn.ID)
	}
}

func findNodeSourceContaining(graph *ContextGraph, kind ContextKind, source string) *ContextNode {
	for _, node := range graph.Nodes {
		if node.Kind == kind && strings.Contains(node.Source, source) {
			return node
		}
	}
	return nil
}
