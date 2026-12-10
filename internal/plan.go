package errfmt

import (
	"bytes"
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type edit struct {
	start, end int
	text       string
}

type filePlan struct {
	path              string
	original, updated []byte
	edits             []edit
}

func planSources(sources map[string]*sourceFile, wrapDirect bool) ([]filePlan, error) {
	var plans []filePlan
	for _, path := range slices.Sorted(maps.Keys(sources)) {
		src := sources[path]
		edits := editsForSource(src, wrapDirect)
		if len(edits) == 0 {
			continue
		}
		updated, edits, err := applyEdits(src.original, edits)
		if err != nil {
			return nil, fmt.Errorf("plan %s: %w", path, err)
		}
		plans = append(plans, filePlan{path: path, original: src.original, updated: updated, edits: edits})
	}
	return plans, nil
}

func editsForSource(src *sourceFile, wrapDirect bool) []edit {
	file := src.variants[0].file
	var imports []*ast.ImportSpec
	for _, spec := range file.Imports {
		if path, _ := strconv.Unquote(spec.Path.Value); path == "fmt" {
			imports = append(imports, spec)
		}
	}

	type directReturn struct {
		id     *ast.Ident
		pos    *token.File
		format string
		callee string
	}
	var edits []edit
	var direct []directReturn
	needsNewName := false
	for _, variant := range src.variants {
		for _, match := range candidates(variant, wrapDirect) {
			if match.id != nil {
				callee := visibleErrorf(variant.pkg.TypesInfo, variant.file, imports, match.id.Pos())
				direct = append(direct, directReturn{match.id, variant.pos, match.format, callee})
				needsNewName = needsNewName || callee == ""
				continue
			}
			change := literalEdit(src.original, variant.pos, match.literal, match.format)
			if string(src.original[change.start:change.end]) != change.text {
				edits = append(edits, change)
			}
		}
	}

	var newCallee string
	if needsNewName {
		var scopes []*types.Scope
		for _, variant := range src.variants {
			scopes = append(scopes, variant.pkg.Types.Scope(), variant.pkg.TypesInfo.Scopes[variant.file])
		}
		name := availableName(src.variants[0].file, scopes)
		newCallee = name + ".Errorf"
		pos := src.variants[0].pos
		if len(imports) == 0 {
			edits = append(edits, addImport(src.original, pos, file.Decls[0], name))
		} else {
			spec := imports[0]
			edits = append(edits, nameImport(src.original, pos, spec, name))
			for _, variant := range src.variants {
				edits = append(edits, renameUses(variant, spec, name)...)
			}
		}
	}

	for _, target := range direct {
		callee := target.callee
		if newCallee != "" {
			callee = newCallee
		}
		text := callee + "(" + target.format + ", " + target.id.Name + ")"
		edits = append(edits, edit{target.pos.Offset(target.id.Pos()), target.pos.Offset(target.id.End()), text})
	}
	return edits
}

func literalEdit(original []byte, pos *token.File, literal *ast.BasicLit, text string) edit {
	start := pos.Offset(literal.Pos())
	end := pos.Offset(literal.End())
	if original[start] == '`' {
		// AST values of raw string literals can omit carriage returns.
		end = start + 2 + bytes.IndexByte(original[start+1:], '`')
	}
	return edit{start, end, text}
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

func availableName(file *ast.File, scopes []*types.Scope) string {
	used := make(map[string]bool)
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

func addImport(original []byte, pos *token.File, first ast.Decl, name string) edit {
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
	offset := pos.Offset(start)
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
	return edit{offset, offset, text}
}

func nameImport(original []byte, pos *token.File, spec *ast.ImportSpec, name string) edit {
	if spec.Name == nil {
		start := pos.Offset(spec.Path.Pos())
		return edit{start, start, name + " "}
	}
	start, end := pos.Offset(spec.Name.Pos()), pos.Offset(spec.Name.End())
	if spec.Name.Name == "_" && name == "fmt" {
		if original[end] == ' ' || original[end] == '\t' {
			end++
		}
		name = ""
	}
	return edit{start, end, name}
}

func renameUses(file typedFile, spec *ast.ImportSpec, name string) []edit {
	info := file.pkg.TypesInfo
	imported := info.PkgNameOf(spec)
	dot := importName(spec) == "."
	var edits []edit
	selectors := make(map[*ast.Ident]bool)
	for node := range ast.Preorder(file.file) {
		switch node := node.(type) {
		case *ast.SelectorExpr:
			selectors[node.Sel] = true
		case *ast.Ident:
			obj := info.Uses[node]
			if obj == nil || selectors[node] {
				continue
			}
			start := file.pos.Offset(node.Pos())
			switch {
			case obj == imported:
				edits = append(edits, edit{start, file.pos.Offset(node.End()), name})
			case dot && obj.Parent() == imported.Imported().Scope():
				edits = append(edits, edit{start, start, name + "."})
			}
		}
	}
	return edits
}

func applyEdits(original []byte, edits []edit) ([]byte, []edit, error) {
	slices.SortFunc(edits, func(a, b edit) int {
		if a.start != b.start {
			return cmp.Compare(a.start, b.start)
		}
		return cmp.Compare(a.end, b.end)
	})
	edits = slices.Compact(edits)
	size := len(original)
	for i, change := range edits {
		if change.start < 0 || change.end < change.start || change.end > len(original) {
			return nil, nil, fmt.Errorf("invalid edit range %d:%d", change.start, change.end)
		}
		if i > 0 && (edits[i-1].end > change.start || edits[i-1].start == change.start) {
			return nil, nil, fmt.Errorf("conflicting edits at byte %d", change.start)
		}
		size += len(change.text) - (change.end - change.start)
	}
	out := make([]byte, size)
	end := len(original)
	for i := len(edits) - 1; i >= 0; i-- {
		change := edits[i]
		size -= end - change.end
		copy(out[size:], original[change.end:end])
		size -= len(change.text)
		copy(out[size:], change.text)
		end = change.start
	}
	copy(out[:size], original[:end])
	return out, edits, nil
}
