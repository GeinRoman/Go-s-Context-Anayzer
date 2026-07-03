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

func TestBuildContextGraphAndConnectContextFunctionsCase3(t *testing.T) {
	graph := buildConnectedGraphForPackage(t, "case3")
	counts := countNodesByKind(graph)

	if counts[ContextBackground] != 1 {
		t.Fatalf("background nodes = %d, want 1", counts[ContextBackground])
	}
	if counts[ContextTODO] != 1 {
		t.Fatalf("todo nodes = %d, want 1", counts[ContextTODO])
	}
	if counts[ContextReturn] != 2 {
		t.Fatalf("return nodes = %d, want 2", counts[ContextReturn])
	}
	if counts[ContextCallResult] != 2 {
		t.Fatalf("call result nodes = %d, want 2", counts[ContextCallResult])
	}

	returns := graph.FunctionByName("case3.condition").Returns[0]
	if len(returns) != 2 {
		t.Fatalf("condition returns = %v, want two possible return nodes", returns)
	}

	results := findNodesSourceContaining(graph, ContextCallResult, "case3.condition")
	if len(results) != 2 {
		t.Fatalf("condition call results = %d, want 2", len(results))
	}
	for _, result := range results {
		parents := graph.ParentsOf(result.ID)
		for _, returnID := range returns {
			if !containsNodeID(parents, returnID) {
				t.Fatalf("condition result %d parents = %v, want return parent %d", result.ID, parents, returnID)
			}
		}
	}
}

func TestBuildContextGraphAndConnectContextFunctionsCase4(t *testing.T) {
	graph := buildConnectedGraphForPackage(t, "case4")
	counts := countNodesByKind(graph)

	if counts[ContextParam] < 6 {
		t.Fatalf("param nodes = %d, want at least 6", counts[ContextParam])
	}
	if counts[ContextReturn] < 8 {
		t.Fatalf("return nodes = %d, want at least 8", counts[ContextReturn])
	}
	if counts[ContextWithValue] < 3 {
		t.Fatalf("with value nodes = %d, want at least 3", counts[ContextWithValue])
	}
	if counts[ContextWithCancel] != 1 {
		t.Fatalf("with cancel nodes = %d, want 1", counts[ContextWithCancel])
	}
	if counts[ContextBackground] != 1 {
		t.Fatalf("background nodes = %d, want 1", counts[ContextBackground])
	}

	for _, name := range []string{
		"case4.base",
		"case4.Wrapper.Wrap",
		"case4.callFn",
		"case4.useClosures",
		"case4.factory",
		"case4.useFactory",
		"case4.useMethod",
	} {
		if graph.FunctionByName(name) == nil {
			t.Fatalf("missing function info for %s", name)
		}
	}

	if closureCount := countFunctionsContaining(graph, "$"); closureCount < 3 {
		t.Fatalf("closure functions = %d, want at least 3", closureCount)
	}
	assertUniqueFunctionIDs(t, graph)
	assertCase4MethodConnections(t, graph)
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

	passContextParam, _ := graph.Node(graph.FunctionByName("case2.passContext").Params[0])
	if passContextParam == nil || !containsNodeID(graph.ParentsOf(passContextParam.ID), requestContext.ID) {
		t.Fatalf("passContext param parents = %v, want request context node %d", graph.ParentsOf(passContextParam.ID), requestContext.ID)
	}

	makeContextParam, _ := graph.Node(graph.FunctionByName("case2.makeContext").Params[0])
	if makeContextParam == nil || !containsNodeID(graph.ParentsOf(makeContextParam.ID), requestContext.ID) {
		t.Fatalf("makeContext param parents = %v, want request context node %d", graph.ParentsOf(makeContextParam.ID), requestContext.ID)
	}

	makeContextReturnIDs := graph.FunctionByName("case2.makeContext").Returns[0]
	makeContextResult := findNodeSourceContaining(graph, ContextCallResult, "case2.makeContext")
	if makeContextResult == nil {
		t.Fatal("missing makeContext result node")
	}
	if len(makeContextReturnIDs) != 1 || !containsNodeID(graph.ParentsOf(makeContextResult.ID), makeContextReturnIDs[0]) {
		t.Fatalf("makeContext result parents = %v, want return nodes %v", graph.ParentsOf(makeContextResult.ID), makeContextReturnIDs)
	}
}

func assertCase4MethodConnections(t *testing.T, graph *ContextGraph) {
	t.Helper()

	wrap := graph.FunctionByName("case4.Wrapper.Wrap")
	if wrap == nil {
		t.Fatal("missing Wrapper.Wrap function")
	}
	if len(wrap.Params) == 0 || len(wrap.Returns[0]) == 0 {
		t.Fatalf("Wrapper.Wrap info is incomplete: %#v", wrap)
	}

	wrapResult := findNodeSourceContaining(graph, ContextCallResult, "Wrap")
	if wrapResult == nil {
		t.Fatal("missing call result for Wrapper.Wrap")
	}
	for _, returnID := range wrap.Returns[0] {
		if !containsNodeID(graph.ParentsOf(wrapResult.ID), returnID) {
			t.Fatalf("Wrapper.Wrap result parents = %v, want return parent %d", graph.ParentsOf(wrapResult.ID), returnID)
		}
	}

	base := graph.FunctionByName("case4.base")
	if base == nil || len(base.Returns[0]) == 0 {
		t.Fatalf("base info is incomplete: %#v", base)
	}
	baseResult := findNodeSourceContaining(graph, ContextCallResult, "case4.base")
	if baseResult == nil {
		t.Fatal("missing call result for base")
	}
	for _, returnID := range base.Returns[0] {
		if !containsNodeID(graph.ParentsOf(baseResult.ID), returnID) {
			t.Fatalf("base result parents = %v, want return parent %d", graph.ParentsOf(baseResult.ID), returnID)
		}
	}
}

func assertUniqueFunctionIDs(t *testing.T, graph *ContextGraph) {
	t.Helper()

	seen := make(map[string]FunctionID)
	for id := range graph.Funcs {
		key := id.String()
		if existing, ok := seen[key]; ok {
			t.Fatalf("duplicate function ID string %q for %#v and %#v", key, existing, id)
		}
		seen[key] = id
	}
}

func countFunctionsContaining(graph *ContextGraph, needle string) int {
	count := 0
	for id := range graph.Funcs {
		if strings.Contains(id.Name, needle) {
			count++
		}
	}
	return count
}

func findNodeSourceContaining(graph *ContextGraph, kind ContextKind, source string) *ContextNode {
	nodes := findNodesSourceContaining(graph, kind, source)
	if len(nodes) == 0 {
		return nil
	}
	return nodes[0]
}

func findNodesSourceContaining(graph *ContextGraph, kind ContextKind, source string) []*ContextNode {
	nodes := make([]*ContextNode, 0)
	for _, node := range graph.Nodes {
		if node.Kind == kind && strings.Contains(node.Source, source) {
			nodes = append(nodes, node)
		}
	}
	return nodes
}
