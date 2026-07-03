package internal

import (
	"go/token"
	"strings"
	"testing"
)

func testFunctionID(name string) FunctionID {
	idx := strings.LastIndex(name, ".")
	if idx == -1 {
		return FunctionID{Name: name}
	}
	return FunctionID{Package: name[:idx], Name: name[idx+1:]}
}

func TestContextGraphAddNode(t *testing.T) {
	graph := NewContextGraph()
	pos := token.Position{Filename: "p.go", Line: 10, Column: 5}

	root := graph.AddNode(ContextBackground, testFunctionID("case1.f"), pos, NoNode, "context.Background")
	child := graph.AddNode(ContextWithCancel, testFunctionID("case1.f"), pos, root.ID, "context.WithCancel")

	if root.ID != 1 {
		t.Fatalf("root ID = %d, want 1", root.ID)
	}
	if child.ID != 2 {
		t.Fatalf("child ID = %d, want 2", child.ID)
	}
	if !containsNodeID(graph.ParentsOf(child.ID), root.ID) {
		t.Fatalf("child parents = %v, want parent %d", graph.ParentsOf(child.ID), root.ID)
	}
	if root.Source != "context.Background" {
		t.Fatalf("root source = %q, want context.Background", root.Source)
	}
	if len(graph.Roots) != 1 || graph.Roots[0] != root.ID {
		t.Fatalf("roots = %v, want [%d]", graph.Roots, root.ID)
	}
	children := graph.Children[root.ID]
	if len(children) != 1 || children[0] != child.ID {
		t.Fatalf("children for root = %v, want [%d]", children, child.ID)
	}

	stored, ok := graph.Node(child.ID)
	if !ok {
		t.Fatalf("node %d not stored", child.ID)
	}
	if stored != child {
		t.Fatal("stored node differs from returned node")
	}
}

func TestContextGraphExternalSourceKinds(t *testing.T) {
	graph := NewContextGraph()
	pos := token.Position{Filename: "handler.go", Line: 8, Column: 9}

	method := graph.AddNode(ContextCallResult, testFunctionID("case1.handler"), pos, NoNode, "(*net/http.Request).Context")
	field := graph.AddNode(ContextField, testFunctionID("case1.worker"), pos, NoNode, "Worker.ctx")
	external := graph.AddNode(ContextCallResult, testFunctionID("case1.f"), pos, NoNode, "github.com/acme/lib.Context")

	if method.Kind != ContextCallResult || method.Source != "(*net/http.Request).Context" {
		t.Fatalf("method node = %#v, want method result source", method)
	}
	if field.Kind != ContextField || field.Source != "Worker.ctx" {
		t.Fatalf("field node = %#v, want field source", field)
	}
	if external.Kind != ContextCallResult || external.Source != "github.com/acme/lib.Context" {
		t.Fatalf("external node = %#v, want external call source", external)
	}
}

func TestContextGraphFunction(t *testing.T) {
	graph := NewContextGraph()

	info := graph.Function(testFunctionID("case1.f"))
	info.Params[0] = 1
	info.Returns[0] = []NodeID{2}
	info.Calls = append(info.Calls, ContextCall{
		CallerFunc: testFunctionID("case1.f"),
		CalleeFunc: testFunctionID("case1.g"),
		Kind:       ContextStaticCall,
		Args:       map[int]NodeID{0: 1},
		Results:    map[int]NodeID{0: 2},
	})

	stored := graph.Function(testFunctionID("case1.f"))
	if stored != info {
		t.Fatal("function info was not reused")
	}
	if stored.Params[0] != 1 {
		t.Fatalf("param node = %d, want 1", stored.Params[0])
	}
	if len(stored.Returns[0]) != 1 || stored.Returns[0][0] != 2 {
		t.Fatalf("return nodes = %v, want [2]", stored.Returns[0])
	}
	if len(stored.Calls) != 1 || stored.Calls[0].CalleeFunc.String() != "case1.g" {
		t.Fatalf("calls = %#v, want one call to case1.g", stored.Calls)
	}
	if stored.Calls[0].Kind != ContextStaticCall {
		t.Fatalf("call kind = %q, want %q", stored.Calls[0].Kind, ContextStaticCall)
	}
	if len(stored.Calls[0].Results) != 1 || stored.Calls[0].Results[0] != 2 {
		t.Fatalf("call results = %v, want {0:2}", stored.Calls[0].Results)
	}
}
