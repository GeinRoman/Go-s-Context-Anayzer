package internal

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

var ContextAnalyzer = &analysis.Analyzer{
	Name: "contextanalyzer",
	Doc:  "detects calls to context.Background and context.TODO",
	Run:  run,
}

func run(pass *analysis.Pass) (interface{}, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			name, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			if name.Name != "context" {
				return true
			}
			obj := pass.TypesInfo.Uses[name]
			if obj == nil {
				return true
			}
			pkg, ok := obj.(*types.PkgName)
			if !ok || pkg.Imported().Path() != "context" {
				return true
			}
			funcName := sel.Sel.Name
			if funcName != "Background" && funcName != "TODO" {
				return true
			}
			pass.ReportRangef(call, "call to context.%s at line %d", funcName, pass.Fset.Position(call.Pos()).Line)
			return true
		})
	}
	return nil, nil
}
