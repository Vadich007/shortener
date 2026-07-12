// Package noosexit содержит анализатор noosexit, запрещающий прямой вызов
// os.Exit внутри функции main пакета main.
//
// Использование прямого os.Exit в main затрудняет тестирование программы и
// обходит отложенные вызовы (defer), что может приводить к утечке ресурсов
// или потере данных, накопленных в буферах (логи, файлы и т.п.). Вместо
// этого рекомендуется возвращать код завершения из отдельной функции
// (например, run) и вызывать os.Exit единственный раз уже за пределами
// логики программы, либо использовать panic/recover и штатное завершение.
//
// Анализатор проверяет только пакет main и только тело функции main этого
// пакета: любой вызов os.Exit внутри неё (в том числе вложенный в другие
// блоки — if, for, замыкания и т.д.) считается нарушением. Вызовы os.Exit
// в других функциях пакета main или в других пакетах анализатором не
// проверяются.
package noosexit

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer запрещает прямой вызов os.Exit в функции main пакета main.
var Analyzer = &analysis.Analyzer{
	Name: "noosexit",
	Doc:  "check for direct calls to os.Exit in function main of package main",
	Run:  run,
}

func run(pass *analysis.Pass) (interface{}, error) {
	// Помимо пакетов main проекта, загрузчик анализа синтезирует отдельный
	// пакет main для каждого тестового бинарника (его путь оканчивается на
	// ".test"). Его функция main сгенерирована самим go test и всегда
	// содержит os.Exit(m.Run()) — это не код проекта, поэтому такие пакеты
	// пропускаем.
	if pass.Pkg.Name() != "main" || strings.HasSuffix(pass.Pkg.Path(), ".test") {
		return nil, nil
	}

	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)
			if !ok || funcDecl.Recv != nil || funcDecl.Name.Name != "main" || funcDecl.Body == nil {
				continue
			}

			ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if isOSExitCall(pass, call) {
					pass.Reportf(call.Pos(), "прямой вызов os.Exit запрещён в функции main пакета main")
				}
				return true
			})
		}
	}

	return nil, nil
}

// isOSExitCall определяет, является ли вызов вызовом функции os.Exit
func isOSExitCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Exit" {
		return false
	}

	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}

	pkgName, ok := pass.TypesInfo.Uses[ident].(*types.PkgName)
	if !ok {
		return false
	}

	return pkgName.Imported().Path() == "os"
}
