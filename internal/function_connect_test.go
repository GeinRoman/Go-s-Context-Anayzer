package internal

import (
	"go/token"
	"slices"
	"testing"
)

func TestConnectContextFunctions(t *testing.T) {
	graph := NewContextGraph()
	pos := token.Position{Filename: "p.go", Line: 10, Column: 5}
	arg := graph.AddNode(ContextCallResult, "case2.handler", pos, NoNode, "(*net/http.Request).Context")
	param := graph.AddNode(ContextParam, "case2.receive", pos, NoNode, "ctx")
	ret := graph.AddNode(ContextReturn, "case2.makeContext", pos, NoNode, "return[0]")
	result := graph.AddNode(ContextCallResult, "case2.handler", pos, NoNode, "case2.makeContext")

	receive := graph.Function("case2.receive")
	receive.Params[0] = param.ID
	makeContext := graph.Function("case2.makeContext")
	makeContext.Returns[0] = ret.ID
	handler := graph.Function("case2.handler")
	handler.Calls = append(handler.Calls,
		ContextCall{
			CallerFunc: "case2.handler",
			CalleeFunc: "case2.receive",
			Kind:       ContextStaticCall,
			Args:       map[int]NodeID{0: arg.ID},
		},
		ContextCall{
			CallerFunc: "case2.handler",
			CalleeFunc: "case2.makeContext",
			Kind:       ContextStaticCall,
			Results:    map[int]NodeID{0: result.ID},
		},
	)

	ConnectContextFunctions(graph)

	if param.ParentID != arg.ID {
		t.Fatalf("param parent = %d, want %d", param.ParentID, arg.ID)
	}
	if result.ParentID != ret.ID {
		t.Fatalf("result parent = %d, want %d", result.ParentID, ret.ID)
	}
	if containsNodeID(graph.Roots, param.ID) {
		t.Fatalf("param node %d is still a root: %v", param.ID, graph.Roots)
	}
	if containsNodeID(graph.Roots, result.ID) {
		t.Fatalf("result node %d is still a root: %v", result.ID, graph.Roots)
	}
	if !containsNodeID(graph.Children[arg.ID], param.ID) {
		t.Fatalf("arg children = %v, want child %d", graph.Children[arg.ID], param.ID)
	}
	if !containsNodeID(graph.Children[ret.ID], result.ID) {
		t.Fatalf("return children = %v, want child %d", graph.Children[ret.ID], result.ID)
	}
}

func containsNodeID(ids []NodeID, want NodeID) bool {
	return slices.Contains(ids, want)
}
