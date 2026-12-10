package errfmt

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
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
		name := availableName(file, []*types.Scope{pass.Pkg.Scope(), pass.TypesInfo.Scopes[file]})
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
