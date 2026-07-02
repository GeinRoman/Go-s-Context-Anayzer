package internal

import (
	"go/token"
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

type ContextNode struct {
	ID       NodeID
	Kind     ContextKind
	Func     string
	Pos      token.Position
	ParentID NodeID
	Source   string
}

type ContextGraph struct {
	nextID   NodeID
	Nodes    map[NodeID]*ContextNode
	Roots    []NodeID
	Children map[NodeID][]NodeID
	Funcs    map[string]*FunctionContextInfo
}

type FunctionContextInfo struct {
	Func    string
	Params  map[int]NodeID
	Returns map[int]NodeID
	Calls   []ContextCall
}

type ContextCall struct {
	CallerFunc string
	CalleeFunc string
	Kind       ContextCallKind
	Pos        token.Position
	Args       map[int]NodeID
	Results    map[int]NodeID
}

func NewContextGraph() *ContextGraph {
	return &ContextGraph{
		Nodes:    make(map[NodeID]*ContextNode),
		Children: make(map[NodeID][]NodeID),
		Funcs:    make(map[string]*FunctionContextInfo),
	}
}

func (g *ContextGraph) AddNode(kind ContextKind, fn string, pos token.Position, parentID NodeID, source string) *ContextNode {
	g.nextID++
	id := g.nextID

	node := &ContextNode{
		ID:       id,
		Kind:     kind,
		Func:     fn,
		Pos:      pos,
		ParentID: parentID,
		Source:   source,
	}
	g.Nodes[id] = node

	if parentID == NoNode {
		g.Roots = append(g.Roots, id)
	} else {
		g.Children[parentID] = append(g.Children[parentID], id)
	}

	return node
}

func (g *ContextGraph) Node(id NodeID) (*ContextNode, bool) {
	node, ok := g.Nodes[id]
	return node, ok
}

func (g *ContextGraph) Function(fn string) *FunctionContextInfo {
	info, ok := g.Funcs[fn]
	if ok {
		return info
	}

	info = &FunctionContextInfo{
		Func:    fn,
		Params:  make(map[int]NodeID),
		Returns: make(map[int]NodeID),
	}
	g.Funcs[fn] = info

	return info
}
