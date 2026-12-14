package errfmt

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports error returns whose message is not prefixed with the name
// of the function or method that returns it.
var Analyzer = &analysis.Analyzer{
	Name: "errfmt",
	Doc:  "report error returns whose message lacks the returning function name prefix",
	URL:  "https://github.com/UnagamiKanta/errfmt",
	Run:  runAnalyzer,
}

func init() {
	Analyzer.Flags.Bool("wrap-direct", false, "also report direct error returns that should be wrapped with %w")
}

func runAnalyzer(pass *analysis.Pass) (any, error) {
	wrapDirect := pass.Analyzer.Flags.Lookup("wrap-direct").Value.String() == "true"
	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}
		matches := findCandidates(pass.TypesInfo, file, wrapDirect)
		reportLiterals(pass, matches)
		if err := reportDirects(pass, file, matches); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

func reportLiterals(pass *analysis.Pass, matches []candidate) {
	for _, match := range matches {
		if match.literal == nil || match.literal.Value == match.format {
			continue
		}
		pass.Report(analysis.Diagnostic{
			Pos:     match.literal.Pos(),
			End:     match.literal.End(),
			Message: fmt.Sprintf("error message should be %s", match.format),
			SuggestedFixes: []analysis.SuggestedFix{{
				Message: "Replace the message with " + match.format,
				TextEdits: []analysis.TextEdit{{
					Pos:     match.literal.Pos(),
					End:     match.literal.End(),
					NewText: []byte(match.format),
				}},
			}},
		})
	}
}

// reportDirects reports direct error returns. Every fix of a file carries the
// same import edits so that the driver can merge fixes applied together.
func reportDirects(pass *analysis.Pass, file *ast.File, matches []candidate) error {
	var imports []*ast.ImportSpec
	for _, spec := range file.Imports {
		if path, _ := strconv.Unquote(spec.Path.Value); path == "fmt" {
			imports = append(imports, spec)
		}
	}

	tokFile := pass.Fset.File(file.Pos())
	src, err := pass.ReadFile(tokFile.Name())
	if err != nil {
		return fmt.Errorf("ReadFile: %w", err)
	}
	disabled := newWrapcheckDisabled(pass.Fset, file, src)
	kept := matches[:0:0]
	for _, match := range matches {
		if match.id == nil || !disabled.disabled(match.id) {
			kept = append(kept, match)
		}
	}
	matches = kept

	callees := make(map[*ast.Ident]string)
	needsNewName := false
	for _, match := range matches {
		if match.id == nil {
			continue
		}
		callee := visibleErrorf(pass.TypesInfo, file, imports, match.id.Pos())
		callees[match.id] = callee
		needsNewName = needsNewName || callee == ""
	}
	if len(callees) == 0 {
		return nil
	}

	var importEdits []analysis.TextEdit
	newCallee := ""
	if needsNewName {
		name := availableName(file, []*types.Scope{pass.Pkg.Scope(), pass.TypesInfo.Scopes[file]}, siblingTestNames(pass.Fset, file))
		newCallee = name + ".Errorf"
		var err error
		if importEdits, err = importFix(pass, file, imports, name); err != nil {
			return fmt.Errorf("importFix: %w", err)
		}
	}

	for _, match := range matches {
		if match.id == nil {
			continue
		}
		callee := callees[match.id]
		if newCallee != "" {
			callee = newCallee
		}
		edits := append([]analysis.TextEdit(nil), importEdits...)
		edits = append(edits, analysis.TextEdit{
			Pos:     match.id.Pos(),
			End:     match.id.End(),
			NewText: []byte(callee + "(" + match.format + ", " + match.id.Name + ")"),
		})
		pass.Report(analysis.Diagnostic{
			Pos:     match.id.Pos(),
			End:     match.id.End(),
			Message: fmt.Sprintf("error is returned without a prefix; wrap it with %s", match.format),
			SuggestedFixes: []analysis.SuggestedFix{{
				Message:   "Wrap the error with " + match.format,
				TextEdits: edits,
			}},
		})
	}
	return nil
}

// importFix makes "fmt" usable as name in file.
func importFix(pass *analysis.Pass, file *ast.File, imports []*ast.ImportSpec, name string) ([]analysis.TextEdit, error) {
	tokFile := pass.Fset.File(file.Pos())
	original, err := pass.ReadFile(tokFile.Name())
	if err != nil {
		return nil, err
	}
	if len(imports) == 0 {
		if edit, ok := mergeImportEdit(original, tokFile, file, name); ok {
			return []analysis.TextEdit{edit}, nil
		}
		return []analysis.TextEdit{addImportEdit(original, tokFile, file.Decls[0], name)}, nil
	}
	spec := imports[0]
	edits := []analysis.TextEdit{nameImportEdit(original, tokFile, spec, name)}
	return append(edits, renameUsesEdits(pass.TypesInfo, file, spec, name)...), nil
}

func addImportEdit(original []byte, tokFile *token.File, first ast.Decl, name string) analysis.TextEdit {
	start := first.Pos()
	switch decl := first.(type) {
	case *ast.GenDecl:
		if decl.Doc != nil {
			start = decl.Doc.Pos()
		}
	case *ast.FuncDecl:
		if decl.Doc != nil {
			start = decl.Doc.Pos()
		}
	}
	offset := tokFile.Offset(start)
	lineStart := bytes.LastIndexByte(original[:offset], '\n') + 1
	if len(bytes.TrimSpace(original[lineStart:offset])) == 0 {
		offset = lineStart
	}

	text := "import "
	if name != "fmt" {
		text += name + " "
	}
	text += "\"fmt\"\n\n"
	if lineEnd := bytes.IndexByte(original, '\n'); lineEnd > 0 && original[lineEnd-1] == '\r' {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	pos := tokFile.Pos(offset)
	return analysis.TextEdit{Pos: pos, End: pos, NewText: []byte(text)}
}

func nameImportEdit(original []byte, tokFile *token.File, spec *ast.ImportSpec, name string) analysis.TextEdit {
	if spec.Name == nil {
		return analysis.TextEdit{Pos: spec.Path.Pos(), End: spec.Path.Pos(), NewText: []byte(name + " ")}
	}
	end := tokFile.Offset(spec.Name.End())
	if spec.Name.Name == "_" && name == "fmt" {
		if original[end] == ' ' || original[end] == '\t' {
			end++
		}
		name = ""
	}
	return analysis.TextEdit{Pos: spec.Name.Pos(), End: tokFile.Pos(end), NewText: []byte(name)}
}

func renameUsesEdits(info *types.Info, file *ast.File, spec *ast.ImportSpec, name string) []analysis.TextEdit {
	imported := info.PkgNameOf(spec)
	dot := importName(spec) == "."
	var edits []analysis.TextEdit
	selectors := make(map[*ast.Ident]bool)
	for node := range ast.Preorder(file) {
		switch node := node.(type) {
		case *ast.SelectorExpr:
			selectors[node.Sel] = true
		case *ast.Ident:
			obj := info.Uses[node]
			if obj == nil || selectors[node] {
				continue
			}
			switch {
			case obj == imported:
				edits = append(edits, analysis.TextEdit{Pos: node.Pos(), End: node.End(), NewText: []byte(name)})
			case dot && obj.Parent() == imported.Imported().Scope():
				edits = append(edits, analysis.TextEdit{Pos: node.Pos(), End: node.Pos(), NewText: []byte(name + ".")})
			}
		}
	}
	return edits
}

func importName(spec *ast.ImportSpec) string {
	if spec != nil && spec.Name != nil {
		return spec.Name.Name
	}
	return "fmt"
}

func visibleErrorf(info *types.Info, file *ast.File, imports []*ast.ImportSpec, pos token.Pos) string {
	if len(imports) == 0 {
		return ""
	}
	scope := info.Scopes[file].Innermost(pos)
	for _, spec := range imports {
		imported := info.PkgNameOf(spec)
		switch name := importName(spec); name {
		case ".":
			_, obj := scope.LookupParent("Errorf", pos)
			if obj == imported.Imported().Scope().Lookup("Errorf") {
				return "Errorf"
			}
		case "_":
		default:
			_, obj := scope.LookupParent(name, pos)
			if obj == imported {
				return name + ".Errorf"
			}
		}
	}
	return ""
}

func availableName(file *ast.File, scopes []*types.Scope, reserved []string) string {
	used := make(map[string]bool)
	for _, name := range reserved {
		used[name] = true
	}
	ast.Inspect(file, func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok {
			used[id.Name] = true
		}
		return true
	})
	for _, scope := range scopes {
		for _, name := range scope.Names() {
			used[name] = true
		}
	}
	for i := 0; ; i++ {
		name := "fmt"
		if i == 1 {
			name = "errfmtstd"
		} else if i > 1 {
			name = "errfmtstd" + strconv.Itoa(i)
		}
		if !used[name] {
			return name
		}
	}
}

// siblingTestNames returns the top-level names declared in the _test.go files
// next to file. Their package is analyzed in a separate pass, so a name chosen
// here must not collide with them, or the two passes would pick different
// import names and their fixes would conflict.
func siblingTestNames(fset *token.FileSet, file *ast.File) []string {
	dir := filepath.Dir(fset.File(file.Pos()).Name())
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, entry.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, decl := range parsed.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Recv == nil {
					names = append(names, decl.Name.Name)
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					switch spec := spec.(type) {
					case *ast.ValueSpec:
						for _, id := range spec.Names {
							names = append(names, id.Name)
						}
					case *ast.TypeSpec:
						names = append(names, spec.Name.Name)
					}
				}
			}
		}
	}
	return names
}

// mergeImportEdit adds "fmt" to the file's first import declaration, in the
// first group of standard library imports in sorted order, the way goimports
// lays it out. It reports false when there is no such declaration or it is not
// safe to edit.
func mergeImportEdit(original []byte, tokFile *token.File, file *ast.File, name string) (analysis.TextEdit, bool) {
	var decl *ast.GenDecl
	for _, d := range file.Decls {
		if gen, ok := d.(*ast.GenDecl); ok && gen.Tok == token.IMPORT {
			decl = gen
			break
		}
	}
	if decl == nil || len(decl.Specs) == 0 {
		return analysis.TextEdit{}, false
	}
	line := "\"fmt\""
	if name != "fmt" {
		line = name + " " + line
	}
	var edit analysis.TextEdit
	if decl.Lparen.IsValid() {
		edit = insertIntoBlock(original, tokFile, decl, line)
	} else {
		spec := decl.Specs[0].(*ast.ImportSpec)
		if decl.Doc != nil || spec.Doc != nil || spec.Comment != nil || importPath(spec) == "C" {
			return analysis.TextEdit{}, false
		}
		text := original[tokFile.Offset(spec.Pos()):tokFile.Offset(spec.End())]
		var block string
		switch {
		case !isStandardImport(spec):
			block = "import (\n\t" + line + "\n\n\t" + string(text) + "\n)"
		case importPath(spec) < "fmt":
			block = "import (\n\t" + string(text) + "\n\t" + line + "\n)"
		default:
			block = "import (\n\t" + line + "\n\t" + string(text) + "\n)"
		}
		edit = analysis.TextEdit{Pos: decl.Pos(), End: decl.End(), NewText: []byte(block)}
	}
	if lineEnd := bytes.IndexByte(original, '\n'); lineEnd > 0 && original[lineEnd-1] == '\r' {
		edit.NewText = []byte(strings.ReplaceAll(string(edit.NewText), "\n", "\r\n"))
	}
	return edit, true
}

func insertIntoBlock(original []byte, tokFile *token.File, decl *ast.GenDecl, line string) analysis.TextEdit {
	start := func(spec *ast.ImportSpec) token.Pos {
		if spec.Doc != nil {
			return spec.Doc.Pos()
		}
		return spec.Pos()
	}
	lineStart := func(pos token.Pos) token.Pos {
		offset := tokFile.Offset(pos)
		return tokFile.Pos(bytes.LastIndexByte(original[:offset], '\n') + 1)
	}
	var group []*ast.ImportSpec
	var found bool
	specs := make([]*ast.ImportSpec, len(decl.Specs))
	for i, spec := range decl.Specs {
		specs[i] = spec.(*ast.ImportSpec)
	}
	for i := 0; i <= len(specs); i++ {
		if i == len(specs) || (i > 0 && tokFile.Line(start(specs[i]))-tokFile.Line(specs[i-1].End()) > 1) {
			if len(group) > 0 && allStandard(group) {
				found = true
				break
			}
			group = nil
			if i == len(specs) {
				break
			}
		}
		group = append(group, specs[i])
	}
	if !found {
		pos := lineStart(start(specs[0]))
		return analysis.TextEdit{Pos: pos, End: pos, NewText: []byte("\t" + line + "\n\n")}
	}
	for _, spec := range group {
		if importPath(spec) > "fmt" {
			pos := lineStart(start(spec))
			return analysis.TextEdit{Pos: pos, End: pos, NewText: []byte("\t" + line + "\n")}
		}
	}
	end := tokFile.Offset(group[len(group)-1].End())
	newline := bytes.IndexByte(original[end:], '\n')
	pos := tokFile.Pos(end + newline + 1)
	return analysis.TextEdit{Pos: pos, End: pos, NewText: []byte("\t" + line + "\n")}
}

func importPath(spec *ast.ImportSpec) string {
	path, _ := strconv.Unquote(spec.Path.Value)
	return path
}

// isStandardImport reports whether the import looks like a standard library
// package, whose first path element has no dot.
func isStandardImport(spec *ast.ImportSpec) bool {
	first, _, _ := strings.Cut(importPath(spec), "/")
	return !strings.Contains(first, ".")
}

func allStandard(specs []*ast.ImportSpec) bool {
	for _, spec := range specs {
		if !isStandardImport(spec) {
			return false
		}
	}
	return true
}
