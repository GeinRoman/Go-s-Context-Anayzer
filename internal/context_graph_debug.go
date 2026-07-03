package internal

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
)

func PrintContextGraph(g *ContextGraph) {
	var buf bytes.Buffer
	WriteContextGraph(g, &buf)
	fmt.Println(buf.String())
}

func WriteContextGraph(g *ContextGraph, w io.Writer) {
	fmt.Fprintln(w, "ContextGraph")

	fmt.Fprintln(w, "Nodes:")
	for _, id := range sortedNodeIDs(g.Nodes) {
		node := g.Nodes[id]
		fmt.Fprintf(w, "  %d kind=%s func=%s source=%q pos=%s\n", node.ID, node.Kind, node.Func, node.Source, node.Pos)
	}

	fmt.Fprintf(w, "Roots: %s\n", formatNodeIDs(g.Roots))

	fmt.Fprintln(w, "Parents:")
	for _, id := range sortedChildrenParents(g.Parents) {
		fmt.Fprintf(w, "  %d <- %s\n", id, formatNodeIDs(g.Parents[id]))
	}

	fmt.Fprintln(w, "Children:")
	for _, id := range sortedChildrenParents(g.Children) {
		fmt.Fprintf(w, "  %d -> %s\n", id, formatNodeIDs(g.Children[id]))
	}

	fmt.Fprintln(w, "Functions:")
	for _, fn := range sortedFunctionNames(g.Funcs) {
		info := g.Funcs[fn]
		fmt.Fprintf(w, "  %s\n", info.Func)
		fmt.Fprintf(w, "    params: %s\n", formatIndexedNodes(info.Params))
		fmt.Fprintf(w, "    returns: %s\n", formatIndexedNodeIDs(info.Returns))
		fmt.Fprintln(w, "    calls:")
		for _, call := range info.Calls {
			fmt.Fprintf(w, "      %s %s args=%s results=%s pos=%s\n", call.Kind, call.CalleeFunc, formatIndexedNodes(call.Args), formatIndexedNodes(call.Results), call.Pos)
		}
	}
}

func formatIndexedNodeIDs(nodes map[int][]NodeID) string {
	if len(nodes) == 0 {
		return "{}"
	}

	indexes := make([]int, 0, len(nodes))
	for index := range nodes {
		indexes = append(indexes, index)
	}
	sort.Ints(indexes)

	parts := make([]string, 0, len(indexes))
	for _, index := range indexes {
		parts = append(parts, fmt.Sprintf("%d:%s", index, formatNodeIDs(nodes[index])))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func sortedNodeIDs(nodes map[NodeID]*ContextNode) []NodeID {
	ids := make([]NodeID, 0, len(nodes))
	for id := range nodes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func sortedChildrenParents(children map[NodeID][]NodeID) []NodeID {
	ids := make([]NodeID, 0, len(children))
	for id := range children {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func sortedFunctionNames(funcs map[FunctionID]*FunctionContextInfo) []FunctionID {
	names := make([]FunctionID, 0, len(funcs))
	for name := range funcs {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return names[i].String() < names[j].String() })
	return names
}

func formatNodeIDs(ids []NodeID) string {
	if len(ids) == 0 {
		return "[]"
	}

	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprint(id)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func formatIndexedNodes(nodes map[int]NodeID) string {
	if len(nodes) == 0 {
		return "{}"
	}

	indexes := make([]int, 0, len(nodes))
	for index := range nodes {
		indexes = append(indexes, index)
	}
	sort.Ints(indexes)

	parts := make([]string, 0, len(indexes))
	for _, index := range indexes {
		parts = append(parts, fmt.Sprintf("%d:%d", index, nodes[index]))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}
