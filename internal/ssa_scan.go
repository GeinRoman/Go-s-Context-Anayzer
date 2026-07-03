package internal

import (
	"fmt"
	"go/token"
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
	fnID := functionID(pass, fn)
	fnInfo := graph.Function(fnID)
	values := make(map[ssa.Value]NodeID)

	for i, param := range fn.Params {
		if !isContextType(param.Type()) {
			continue
		}

		node := graph.AddNode(ContextParam, fnID, pass.Fset.Position(param.Pos()), NoNode, param.Name())
		fnInfo.Params[i] = node.ID
		values[param] = node.ID
	}

	for _, block := range fn.Blocks {
		for _, instr := range block.Instrs {
			switch instr := instr.(type) {
			case *ssa.Call:
				scanCall(pass, graph, fnInfo, fnID, values, instr)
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
					node := graph.AddNode(ContextReturn, fnID, pass.Fset.Position(instr.Pos()), parentID, fmt.Sprintf("return[%d]", i))
					fnInfo.Returns[i] = append(fnInfo.Returns[i], node.ID)
				}
			}
		}
	}
}

func scanCall(pass *analysis.Pass, graph *ContextGraph, fnInfo *FunctionContextInfo, fnID FunctionID, values map[ssa.Value]NodeID, instr *ssa.Call) {
	call := instr.Common()
	pos := pass.Fset.Position(instr.Pos())

	if name, ok := contextPackageCall(call); ok {
		if kind, ok := contextKindForFunc(name); ok {
			parentID := NoNode
			if len(call.Args) > 0 {
				parentID = values[call.Args[0]]
			}

			node := graph.AddNode(kind, fnID, pos, parentID, "context."+name)
			values[instr] = node.ID
			return
		}
	}

	args, hasContextArg := contextCallArgs(values, call.Args)
	results := make(map[int]NodeID)
	if isContextType(instr.Type()) {
		node := graph.AddNode(ContextCallResult, fnID, pos, NoNode, callSource(call))
		values[instr] = node.ID
		results[0] = node.ID
	}

	if !hasContextArg && len(results) == 0 {
		return
	}

	fnInfo.Calls = append(fnInfo.Calls, ContextCall{
		CallerFunc: fnID,
		CalleeFunc: callFunctionID(pass, call),
		Kind:       contextCallKind(pass, call),
		Pos:        pos,
		Args:       args,
		Results:    results,
	})
}

func functionID(pass *analysis.Pass, fn *ssa.Function) FunctionID {
	id := FunctionID{Name: fn.Name()}
	if fn.Pkg != nil && fn.Pkg.Pkg != nil {
		id.Package = fn.Pkg.Pkg.Path()
	}
	if fn.Signature != nil && fn.Signature.Recv() != nil {
		id.Name = receiverName(fn.Signature.Recv().Type()) + "." + fn.Name()
	}
	setFunctionIDPosition(pass, &id, fn.Pos())
	return id
}

func callFunctionID(pass *analysis.Pass, call *ssa.CallCommon) FunctionID {
	if call.IsInvoke() && call.Method != nil {
		return typesFunctionID(pass, call.Method)
	}
	if call.Method != nil {
		return typesFunctionID(pass, call.Method)
	}
	if callee := call.StaticCallee(); callee != nil {
		if callee.Signature != nil && callee.Signature.Recv() != nil {
			if fn, ok := callee.Object().(*types.Func); ok {
				return typesFunctionID(pass, fn)
			}
		}
		return functionID(pass, callee)
	}
	return FunctionID{Name: callSource(call)}
}

func typesFunctionID(pass *analysis.Pass, fn *types.Func) FunctionID {
	id := FunctionID{Name: fn.Name()}
	if fn.Pkg() != nil {
		id.Package = fn.Pkg().Path()
	}
	if sig, ok := fn.Type().(*types.Signature); ok && sig.Recv() != nil {
		id.Name = receiverName(sig.Recv().Type()) + "." + fn.Name()
	}
	setFunctionIDPosition(pass, &id, fn.Pos())
	return id
}

func setFunctionIDPosition(pass *analysis.Pass, id *FunctionID, pos token.Pos) {
	position := pass.Fset.Position(pos)
	if position.Filename == "" {
		return
	}
	id.File = position.Filename
	id.Line = position.Line
	id.Column = position.Column
}

func receiverName(t types.Type) string {
	switch t := t.(type) {
	case *types.Pointer:
		return "(*" + receiverName(t.Elem()) + ")"
	case *types.Named:
		return t.Obj().Name()
	default:
		return t.String()
	}
}

func contextCallArgs(values map[ssa.Value]NodeID, args []ssa.Value) (map[int]NodeID, bool) {
	result := make(map[int]NodeID)
	hasContextArg := false

	for i, arg := range args {
		if !isContextType(arg.Type()) {
			continue
		}

		hasContextArg = true
		result[i] = values[arg]
	}

	return result, hasContextArg
}

func contextCallKind(pass *analysis.Pass, call *ssa.CallCommon) ContextCallKind {
	if call.IsInvoke() {
		return ContextInvokeCall
	}
	if call.Method != nil {
		return ContextMethodCall
	}
	if callee := call.StaticCallee(); callee != nil {
		if sig := callee.Signature; sig != nil && sig.Recv() != nil {
			return ContextMethodCall
		}
		if callee.Pkg != nil && callee.Pkg.Pkg != nil && callee.Pkg.Pkg == pass.Pkg {
			return ContextStaticCall
		}
	}

	return ContextExternalCall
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
