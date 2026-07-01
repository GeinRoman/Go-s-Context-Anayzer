package internal

import (
	"fmt"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/ssa"
)

func BuildContextGraph(pass *analysis.Pass, ssaResult *buildssa.SSA) *ContextGraph {
	graph := NewContextGraph()

	for _, fn := range ssaResult.SrcFuncs {
		scanFunction(pass, graph, fn)
	}

	return graph
}

func scanFunction(pass *analysis.Pass, graph *ContextGraph, fn *ssa.Function) {
	fnName := fn.String()
	fnInfo := graph.Function(fnName)
	values := make(map[ssa.Value]NodeID)

	for i, param := range fn.Params {
		if !isContextType(param.Type()) {
			continue
		}

		node := graph.AddNode(ContextParam, fnName, pass.Fset.Position(param.Pos()), NoNode, param.Name())
		fnInfo.Params[i] = node.ID
		values[param] = node.ID
	}

	for _, block := range fn.Blocks {
		for _, instr := range block.Instrs {
			switch instr := instr.(type) {
			case *ssa.Call:
				scanCall(pass, graph, fnName, values, instr)
			case *ssa.Extract:
				if instr.Index == 0 {
					if nodeID := values[instr.Tuple]; nodeID != NoNode {
						values[instr] = nodeID
					}
				}
			case *ssa.Return:
				for i, result := range instr.Results {
					if !isContextType(result.Type()) {
						continue
					}

					parentID := values[result]
					node := graph.AddNode(ContextReturn, fnName, pass.Fset.Position(instr.Pos()), parentID, fmt.Sprintf("return[%d]", i))
					fnInfo.Returns[i] = node.ID
				}
			}
		}
	}
}

func scanCall(pass *analysis.Pass, graph *ContextGraph, fnName string, values map[ssa.Value]NodeID, instr *ssa.Call) {
	call := instr.Common()
	pos := pass.Fset.Position(instr.Pos())

	if name, ok := contextPackageCall(call); ok {
		if kind, ok := contextKindForFunc(name); ok {
			parentID := NoNode
			if len(call.Args) > 0 {
				parentID = values[call.Args[0]]
			}

			node := graph.AddNode(kind, fnName, pos, parentID, "context."+name)
			values[instr] = node.ID
			return
		}
	}

	if !isContextType(instr.Type()) {
		return
	}

	kind := ContextUnknown
	if call.IsInvoke() || call.Method != nil {
		kind = ContextMethodResult
	} else if callee := call.StaticCallee(); callee != nil {
		if sig := callee.Signature; sig != nil && sig.Recv() != nil {
			kind = ContextMethodResult
		} else if callee.Pkg == nil || callee.Pkg.Pkg == nil || callee.Pkg.Pkg != pass.Pkg {
			kind = ContextExternalCall
		}
	}

	node := graph.AddNode(kind, fnName, pos, NoNode, callSource(call))
	values[instr] = node.ID
}

func isContextType(t types.Type) bool {
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}

	obj := named.Obj()
	return obj != nil && obj.Name() == "Context" && obj.Pkg() != nil && obj.Pkg().Path() == "context"
}

func contextPackageCall(call *ssa.CallCommon) (string, bool) {
	callee := call.StaticCallee()
	if callee == nil || callee.Pkg == nil || callee.Pkg.Pkg == nil || callee.Pkg.Pkg.Path() != "context" {
		return "", false
	}

	return callee.Name(), true
}

func contextKindForFunc(name string) (ContextKind, bool) {
	switch name {
	case "Background":
		return ContextBackground, true
	case "TODO":
		return ContextTODO, true
	case "WithCancel":
		return ContextWithCancel, true
	case "WithTimeout":
		return ContextWithTimeout, true
	case "WithDeadline":
		return ContextWithDeadline, true
	case "WithValue":
		return ContextWithValue, true
	default:
		return ContextUnknown, false
	}
}

func callSource(call *ssa.CallCommon) string {
	if call.IsInvoke() && call.Method != nil {
		return call.Method.FullName()
	}
	if call.Method != nil {
		return call.Method.FullName()
	}
	if callee := call.StaticCallee(); callee != nil {
		if obj := callee.Object(); obj != nil {
			if fn, ok := obj.(*types.Func); ok {
				return fn.FullName()
			}
			return obj.String()
		}
		return callee.String()
	}

	return ""
}
