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

func (g *ContextGraph) SetParent(nodeID NodeID, parentID NodeID) bool {
	node, ok := g.Nodes[nodeID]
	if !ok || node.ParentID == parentID {
		return ok
	}
	if parentID != NoNode {
		if _, ok := g.Nodes[parentID]; !ok {
			return false
		}
	}

	g.removeChild(node.ParentID, nodeID)
	node.ParentID = parentID
	if parentID == NoNode {
		g.Roots = appendNodeID(g.Roots, nodeID)
	} else {
		g.Children[parentID] = appendNodeID(g.Children[parentID], nodeID)
	}

	return true
}

func (g *ContextGraph) removeChild(parentID NodeID, childID NodeID) {
	if parentID == NoNode {
		g.Roots = removeNodeID(g.Roots, childID)
		return
	}

	g.Children[parentID] = removeNodeID(g.Children[parentID], childID)
	if len(g.Children[parentID]) == 0 {
		delete(g.Children, parentID)
	}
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

func appendNodeID(ids []NodeID, id NodeID) []NodeID {
	for _, existing := range ids {
		if existing == id {
			return ids
		}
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
