// Command reset — генератор методов Reset() для структур, помеченных
// комментарием-директивой "// generate:reset".
//
// # Запуск
//
//	go run ./cmd/reset [путь-до-корня]
//
// Если путь не указан, сканирование начинается с текущей рабочей директории.
// Обычно утилиту запускают из корня модуля через go:generate или вручную:
//
//	go run ./cmd/reset .
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/template"

	"golang.org/x/tools/imports"
)

// marker — текст директивы, по которой утилита находит структуры для генерации.
const marker = "generate:reset"

// genFileName — имя файла, в который складываются все сгенерированные методы пакета.
const genFileName = "reset.gen.go"

// dirsToSkip — служебные директории, которые не участвуют в сканировании.
var dirsToSkip = map[string]bool{
	".git":         true,
	"vendor":       true,
	"testdata":     true,
	"node_modules": true,
}

// pkgUnit хранит распарсенное содержимое одного Go-пакета (одной директории).
type pkgUnit struct {
	dir        string // абсолютный путь до директории пакета
	importPath string // путь импорта пакета относительно модуля
	name       string // имя пакета (package clause)
	fset       *token.FileSet
	files      []*ast.File
}

// markedStruct описывает одну структуру, помеченную директивой generate:reset.
type markedStruct struct {
	unit *pkgUnit
	file *ast.File
	spec *ast.TypeSpec
	strc *ast.StructType
}

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}

	if err := run(root); err != nil {
		panic(fmt.Errorf("reset: %w", err))
	}
}

func run(root string) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve root: %w", err)
	}

	modPath, modDir, err := findModule(absRoot)
	if err != nil {
		return fmt.Errorf("find go.mod: %w", err)
	}

	units, err := collectPackages(absRoot, modDir, modPath)
	if err != nil {
		return fmt.Errorf("collect packages: %w", err)
	}

	registry := buildRegistry(units)

	marked := make(map[string][]markedStruct) // importPath -> структуры пакета
	for _, u := range units {
		for _, f := range u.files {
			for _, d := range f.Decls {
				genDecl, ok := d.(*ast.GenDecl)
				if !ok || genDecl.Tok != token.TYPE {
					continue
				}
				for _, spec := range genDecl.Specs {
					typeSpec, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					structType, ok := typeSpec.Type.(*ast.StructType)
					if !ok {
						continue
					}
					if !hasMarker(genDecl, typeSpec) {
						continue
					}
					marked[u.importPath] = append(marked[u.importPath], markedStruct{
						unit: u,
						file: f,
						spec: typeSpec,
						strc: structType,
					})
				}
			}
		}
	}

	for _, u := range units {
		genPath := filepath.Join(u.dir, genFileName)
		structs := marked[u.importPath]
		if len(structs) == 0 {
			// Помеченных структур не осталось — удаляем устаревший файл, если он есть.
			if _, statErr := os.Stat(genPath); statErr == nil {
				if rmErr := os.Remove(genPath); rmErr != nil {
					return fmt.Errorf("remove stale %s: %w", genPath, rmErr)
				}
			}
			continue
		}

		sort.Slice(structs, func(i, j int) bool {
			return structs[i].spec.Name.Name < structs[j].spec.Name.Name
		})

		src := generatePackageSource(u, structs, registry)

		formatted, err := imports.Process(genPath, src, nil)
		if err != nil {
			return fmt.Errorf("format %s: %w\n%s", genPath, err, src)
		}

		if err := os.WriteFile(genPath, formatted, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", genPath, err)
		}
	}

	return nil
}

// findModule ищет go.mod, поднимаясь от start вверх по дереву директорий, и
// возвращает путь модуля (из директивы module) и директорию, где он лежит.
func findModule(start string) (modPath, modDir string, err error) {
	dir := start
	for {
		gomod := filepath.Join(dir, "go.mod")
		if data, readErr := os.ReadFile(gomod); readErr == nil {
			for _, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "module ") {
					return strings.TrimSpace(strings.TrimPrefix(line, "module")), dir, nil
				}
			}
			return "", "", fmt.Errorf("%s: module directive not found", gomod)
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", "", fmt.Errorf("go.mod not found above %s", start)
		}
		dir = parent
	}
}

// collectPackages обходит директории начиная с root и парсит все Go-пакеты,
// которые встречаются на пути вплоть до листьев дерева.
func collectPackages(root, modDir, modPath string) ([]*pkgUnit, error) {
	var units []*pkgUnit

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		base := d.Name()
		if base != "." && (dirsToSkip[base] || (strings.HasPrefix(base, ".") && base != ".")) {
			return filepath.SkipDir
		}

		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}

		fset := token.NewFileSet()
		var files []*ast.File
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if !strings.HasSuffix(name, ".go") {
				continue
			}
			if strings.HasSuffix(name, "_test.go") || name == genFileName {
				continue
			}

			f, parseErr := parser.ParseFile(fset, filepath.Join(path, name), nil, parser.ParseComments)
			if parseErr != nil {
				return fmt.Errorf("parse %s: %w", filepath.Join(path, name), parseErr)
			}
			files = append(files, f)
		}

		if len(files) == 0 {
			return nil
		}

		rel, err := filepath.Rel(modDir, path)
		if err != nil {
			return err
		}
		importPath := modPath
		if rel != "." {
			importPath = modPath + "/" + filepath.ToSlash(rel)
		}

		units = append(units, &pkgUnit{
			dir:        path,
			importPath: importPath,
			name:       files[0].Name.Name,
			fset:       fset,
			files:      files,
		})

		return nil
	})

	return units, err
}

// hasMarker сообщает, отмечена ли структура директивой generate:reset — либо
// собственным doc-комментарием TypeSpec, либо (для одиночного объявления
// "type X struct{}") doc-комментарием окружающего GenDecl.
func hasMarker(genDecl *ast.GenDecl, typeSpec *ast.TypeSpec) bool {
	if commentHasMarker(typeSpec.Doc) {
		return true
	}
	if len(genDecl.Specs) == 1 && commentHasMarker(genDecl.Doc) {
		return true
	}
	return false
}

func commentHasMarker(group *ast.CommentGroup) bool {
	if group == nil {
		return false
	}
	for _, c := range group.List {
		text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
		if text == marker {
			return true
		}
	}
	return false
}

// buildRegistry строит справочник "путь импорта -> имя структуры", по
// которому во время генерации определяется, обладает ли тип поля методом
// Reset() (то есть тоже помечен директивой generate:reset).
func buildRegistry(units []*pkgUnit) map[string]map[string]bool {
	registry := make(map[string]map[string]bool)

	for _, u := range units {
		for _, f := range u.files {
			for _, d := range f.Decls {
				genDecl, ok := d.(*ast.GenDecl)
				if !ok || genDecl.Tok != token.TYPE {
					continue
				}
				for _, spec := range genDecl.Specs {
					typeSpec, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					if _, ok := typeSpec.Type.(*ast.StructType); !ok {
						continue
					}
					if !hasMarker(genDecl, typeSpec) {
						continue
					}
					if registry[u.importPath] == nil {
						registry[u.importPath] = make(map[string]bool)
					}
					registry[u.importPath][typeSpec.Name.Name] = true
				}
			}
		}
	}

	return registry
}

// fieldKind определяет, каким шаблонным блоком сбрасывается поле структуры.
type fieldKind string

const (
	kindPtrReset    fieldKind = "ptrReset"    // *T, T помечен generate:reset
	kindPtrZero     fieldKind = "ptrZero"     // *T прочих типов
	kindSlice       fieldKind = "slice"       // []T
	kindMap         fieldKind = "map"         // map[K]V
	kindStructReset fieldKind = "structReset" // T помечен generate:reset
	kindZero        fieldKind = "zero"        // всё остальное
)

// fieldData — данные для шаблона одного оператора сброса поля.
type fieldData struct {
	Kind fieldKind
	Sel  string // селектор поля, например "d.Field"
	Zero string // выражение нулевого значения (для kindPtrZero и kindZero)
}

// methodData — данные для шаблона метода Reset() одной структуры.
type methodData struct {
	TypeName string
	Recv     string
	Fields   []fieldData
}

// fileData — данные для шаблона всего файла reset.gen.go.
type fileData struct {
	Package string
	Methods []methodData
}

// resetFileTmpl генерирует исходный код reset.gen.go. Точное форматирование
// (отступы, пустые строки) не имеет значения — результат приводится к
// стандартному виду функцией imports.Process (goimports + gofmt).
var resetFileTmpl = template.Must(template.New("resetFile").Parse(`// Code generated by cmd/reset; DO NOT EDIT.

package {{.Package}}
{{range .Methods}}
// Reset сбрасывает поля {{.TypeName}} к их нулевым значениям.
func ({{.Recv}} *{{.TypeName}}) Reset() {
	if {{.Recv}} == nil {
		return
	}
{{range .Fields}}
{{- if eq .Kind "ptrReset"}}
	if {{.Sel}} != nil {
		{{.Sel}}.Reset()
	}
{{- else if eq .Kind "ptrZero"}}
	if {{.Sel}} != nil {
		*{{.Sel}} = {{.Zero}}
	}
{{- else if eq .Kind "slice"}}
	{{.Sel}} = {{.Sel}}[:0]
{{- else if eq .Kind "map"}}
	clear({{.Sel}})
{{- else if eq .Kind "structReset"}}
	{{.Sel}}.Reset()
{{- else}}
	{{.Sel}} = {{.Zero}}
{{- end}}
{{end}}}
{{end}}`))

// generatePackageSource собирает исходный текст файла reset.gen.go для
// одного пакета: заголовок пакета и методы Reset() для всех переданных структур.
func generatePackageSource(u *pkgUnit, structs []markedStruct, registry map[string]map[string]bool) []byte {
	data := fileData{Package: u.name}

	for _, ms := range structs {
		data.Methods = append(data.Methods, buildMethodData(ms, registry))
	}

	var buf bytes.Buffer
	if err := resetFileTmpl.Execute(&buf, data); err != nil {
		panic(fmt.Errorf("execute reset template: %w", err))
	}

	return buf.Bytes()
}

// buildMethodData строит данные шаблона метода Reset() для одной помеченной структуры.
func buildMethodData(ms markedStruct, registry map[string]map[string]bool) methodData {
	typeName := ms.spec.Name.Name
	recv := receiverName(typeName)

	md := methodData{TypeName: typeName, Recv: recv}

	if ms.strc.Fields == nil {
		return md
	}

	for _, field := range ms.strc.Fields.List {
		names := field.Names
		if len(names) == 0 {
			n := embeddedFieldName(field.Type)
			if n == "" {
				continue
			}
			names = []*ast.Ident{ast.NewIdent(n)}
		}
		for _, n := range names {
			if n.Name == "_" {
				continue
			}
			sel := recv + "." + n.Name
			md.Fields = append(md.Fields, buildFieldData(sel, field.Type, ms, registry))
		}
	}

	return md
}

// receiverName формирует короткое имя приёмника метода из инициалов слов
// имени типа в CamelCase (например, StorageRecord -> sr).
func receiverName(typeName string) string {
	var initials strings.Builder
	for i, r := range typeName {
		if i == 0 || (r >= 'A' && r <= 'Z') {
			initials.WriteRune(r)
		}
	}
	name := strings.ToLower(initials.String())
	if name == "" {
		return "r"
	}
	return name
}

// embeddedFieldName возвращает имя поля для встроенного (анонимного) поля структуры.
func embeddedFieldName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return t.Sel.Name
	case *ast.StarExpr:
		return embeddedFieldName(t.X)
	case *ast.IndexExpr:
		return embeddedFieldName(t.X)
	case *ast.IndexListExpr:
		return embeddedFieldName(t.X)
	default:
		return ""
	}
}

// buildFieldData определяет, каким шаблонным блоком (fieldKind) сбрасывается
// поле с селектором sel типа typ, объявленное в структуре из ms.
func buildFieldData(sel string, typ ast.Expr, ms markedStruct, registry map[string]map[string]bool) fieldData {
	switch t := typ.(type) {
	case *ast.StarExpr:
		if isMarkedType(t.X, ms, registry) {
			return fieldData{Kind: kindPtrReset, Sel: sel}
		}
		return fieldData{Kind: kindPtrZero, Sel: sel, Zero: zeroValueExpr(t.X, ms)}

	case *ast.ArrayType:
		if t.Len == nil {
			return fieldData{Kind: kindSlice, Sel: sel}
		}
		return fieldData{Kind: kindZero, Sel: sel, Zero: zeroValueExpr(typ, ms)}

	case *ast.MapType:
		return fieldData{Kind: kindMap, Sel: sel}

	default:
		if isMarkedType(typ, ms, registry) {
			return fieldData{Kind: kindStructReset, Sel: sel}
		}
		return fieldData{Kind: kindZero, Sel: sel, Zero: zeroValueExpr(typ, ms)}
	}
}

// isMarkedType сообщает, ссылается ли expr на структуру, помеченную
// директивой generate:reset (в текущем пакете или в другом, через селектор pkg.Type).
func isMarkedType(expr ast.Expr, ms markedStruct, registry map[string]map[string]bool) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return registry[ms.unit.importPath][e.Name]
	case *ast.SelectorExpr:
		pkgIdent, ok := e.X.(*ast.Ident)
		if !ok {
			return false
		}
		path, ok := resolveImportPath(ms.file, pkgIdent.Name)
		if !ok {
			return false
		}
		return registry[path][e.Sel.Name]
	default:
		return false
	}
}

// resolveImportPath по алиасу пакета, использованному в файле f,
// находит соответствующий путь импорта.
func resolveImportPath(f *ast.File, alias string) (string, bool) {
	for _, imp := range f.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		if imp.Name != nil {
			if imp.Name.Name == alias {
				return path, true
			}
			continue
		}
		if importBaseName(path) == alias {
			return path, true
		}
	}
	return "", false
}

// importBaseName вычисляет предполагаемое имя пакета по пути импорта:
// последний сегмент пути, за исключением суффикса версии вида /v2, /v3 и т.д.
func importBaseName(path string) string {
	segments := strings.Split(path, "/")
	last := segments[len(segments)-1]
	if len(segments) > 1 && len(last) > 1 && last[0] == 'v' && isDigits(last[1:]) {
		return segments[len(segments)-2]
	}
	return last
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// zeroValueExpr возвращает Go-выражение нулевого значения для типа typ.
// Для известных примитивов используется буквальный нулевой литерал, для
// остальных типов — универсальное выражение *new(T).
func zeroValueExpr(typ ast.Expr, ms markedStruct) string {
	if ident, ok := typ.(*ast.Ident); ok {
		switch ident.Name {
		case "bool":
			return "false"
		case "string":
			return `""`
		case "int", "int8", "int16", "int32", "int64",
			"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
			"byte", "rune", "float32", "float64", "complex64", "complex128":
			return "0"
		}
	}

	return "*new(" + exprString(typ, ms) + ")"
}

// exprString печатает AST-выражение типа обратно в исходный код Go.
func exprString(typ ast.Expr, ms markedStruct) string {
	var b strings.Builder
	if err := printer.Fprint(&b, ms.unit.fset, typ); err != nil {
		// Печать типа не должна завершаться ошибкой для валидного AST,
		// но на случай неожиданного узла подставляем безопасный запасной вариант.
		return "any"
	}
	return b.String()
}
