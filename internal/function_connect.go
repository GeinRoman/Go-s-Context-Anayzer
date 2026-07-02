package internal

func ConnectContextFunctions(graph *ContextGraph) {
	for _, caller := range graph.Funcs {
		for _, call := range caller.Calls {
			callee, ok := graph.Funcs[call.CalleeFunc]
			if !ok {
				continue
			}

			connectCallArgs(graph, call, callee)
			connectCallResults(graph, call, callee)
		}
	}
}

func connectCallArgs(graph *ContextGraph, call ContextCall, callee *FunctionContextInfo) {
	for index, argNodeID := range call.Args {
		if argNodeID == NoNode {
			continue
		}

		paramNodeID := callee.Params[index]
		if paramNodeID == NoNode {
			continue
		}

		graph.AddEdge(argNodeID, paramNodeID)
	}
}

func connectCallResults(graph *ContextGraph, call ContextCall, callee *FunctionContextInfo) {
	for index, resultNodeID := range call.Results {
		if resultNodeID == NoNode {
			continue
		}

		for _, returnNodeID := range callee.Returns[index] {
			if returnNodeID == NoNode {
				continue
			}

			graph.AddEdge(returnNodeID, resultNodeID)
		}
	}
}
