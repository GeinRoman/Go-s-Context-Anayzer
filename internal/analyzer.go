package internal

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
)

var ContextAnalyzer = &analysis.Analyzer{
	Name:     "contextanalyzer",
	Doc:      "recreates context lineage using SSA",
	Requires: []*analysis.Analyzer{buildssa.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	ssa := pass.ResultOf[buildssa.Analyzer].(*buildssa.SSA)
	_ = ssa

	return nil, nil
}
