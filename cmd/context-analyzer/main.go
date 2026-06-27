package main

import (
	"github.com/roman/context-analyzer/internal"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(internal.ContextAnalyzer)
}
