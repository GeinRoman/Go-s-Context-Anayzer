package internal

import (
	"fmt"
	"go/token"
	"slices"
)

type NodeID int

const NoNode NodeID = 0

type ContextKind string

const (
	ContextBackground   ContextKind = "background"
	ContextTODO         ContextKind = "todo"
	ContextWithCancel   ContextKind = "with_cancel"
	ContextWithTimeout  ContextKind = "with_timeout"
	ContextWithDeadline ContextKind = "with_deadline"
	ContextWithValue    ContextKind = "with_value"
	ContextParam        ContextKind = "param"
	ContextReturn       ContextKind = "return"
	ContextCallResult   ContextKind = "call_result"
	ContextField        ContextKind = "field"
	ContextGlobal       ContextKind = "global"
	ContextUnknown      ContextKind = "unknown"
)

type ContextCallKind string

const (
	ContextStaticCall   ContextCallKind = "static"
	ContextMethodCall   ContextCallKind = "method"
	ContextInvokeCall   ContextCallKind = "invoke"
	ContextExternalCall ContextCallKind = "external"
)

type FunctionID struct {
	Package string
	Name    string
	File    string
	Line    int
	Column  int
}

func (id FunctionID) String() string {
	name := id.Name
	if id.Package == "" {
		if id.File == "" {
			return name
		}
		return fmt.Sprintf("%s@%s:%d:%d", name, id.File, id.Line, id.Column)
	}
	if name == "" {
		name = id.Package
	} else {
		name = id.Package + "." + name
	}
	if id.File == "" {
		return name
	}
	return fmt.Sprintf("%s@%s:%d:%d", name, id.File, id.Line, id.Column)
}

type ContextNode struct {
	ID     NodeID
	Kind   ContextKind
	Func   FunctionID
	Pos    token.Position
	Source string
}

type ContextGraph struct {
	nextID   NodeID
	Nodes    map[NodeID]*ContextNode
	Roots    []NodeID
	Parents  map[NodeID][]NodeID
	Children map[NodeID][]NodeID
	Funcs    map[FunctionID]*FunctionContextInfo
}

type FunctionContextInfo struct {
	Func    FunctionID
	Params  map[int]NodeID
	Returns map[int][]NodeID
	Calls   []ContextCall
}

type ContextCall struct {
	CallerFunc FunctionID
	CalleeFunc FunctionID
	Kind       ContextCallKind
	Pos        token.Position
	Args       map[int]NodeID
	Results    map[int]NodeID
}

func NewContextGraph() *ContextGraph {
	return &ContextGraph{
		Roots:    make([]NodeID, 0),
		Nodes:    make(map[NodeID]*ContextNode),
		Parents:  make(map[NodeID][]NodeID),
		Children: make(map[NodeID][]NodeID),
		Funcs:    make(map[FunctionID]*FunctionContextInfo),
	}
}

func (g *ContextGraph) AddNode(kind ContextKind, fn FunctionID, pos token.Position, parentID NodeID, source string) *ContextNode {
	g.nextID++
	id := g.nextID

	node := &ContextNode{
		ID:     id,
		Kind:   kind,
		Func:   fn,
		Pos:    pos,
		Source: source,
	}
	g.Nodes[id] = node
	g.Roots = appendNodeID(g.Roots, id)

	if parentID != NoNode {
		g.AddEdge(parentID, id)
	}

	return node
}

func (g *ContextGraph) Node(id NodeID) (*ContextNode, bool) {
	node, ok := g.Nodes[id]
	return node, ok
}

func (g *ContextGraph) AddEdge(parentID NodeID, childID NodeID) bool {
	if parentID == NoNode || childID == NoNode {
		return false
	}
	if _, ok := g.Nodes[parentID]; !ok {
		return false
	}
	if _, ok := g.Nodes[childID]; !ok {
		return false
	}

	g.Roots = removeNodeID(g.Roots, childID)
	g.Parents[childID] = appendNodeID(g.Parents[childID], parentID)
	g.Children[parentID] = appendNodeID(g.Children[parentID], childID)
	return true
}

func (g *ContextGraph) ParentsOf(id NodeID) []NodeID {
	return g.Parents[id]
}

func (g *ContextGraph) ChildrenOf(id NodeID) []NodeID {
	return g.Children[id]
}

func (g *ContextGraph) Function(fn FunctionID) *FunctionContextInfo {
	info, ok := g.Funcs[fn]
	if ok {
		return info
	}

	info = &FunctionContextInfo{
		Func:    fn,
		Params:  make(map[int]NodeID),
		Returns: make(map[int][]NodeID),
	}
	g.Funcs[fn] = info

	return info
}

func (g *ContextGraph) FunctionByName(name string) *FunctionContextInfo {
	for id, info := range g.Funcs {
		if id.String() == name || id.DisplayName() == name {
			return info
		}
	}
	return nil
}

func (id FunctionID) DisplayName() string {
	if id.Package == "" {
		return id.Name
	}
	if id.Name == "" {
		return id.Package
	}
	return id.Package + "." + id.Name
}

func appendNodeID(ids []NodeID, id NodeID) []NodeID {
	if slices.Contains(ids, id) {
		return ids
	}
	return append(ids, id)
}

func removeNodeID(ids []NodeID, id NodeID) []NodeID {
	for i, existing := range ids {
		if existing == id {
			return append(ids[:i], ids[i+1:]...)
		}
	}
	return ids
}
