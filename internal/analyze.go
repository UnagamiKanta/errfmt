package errfmt

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

var errorType = types.Universe.Lookup("error").Type()
var nilObject = types.Universe.Lookup("nil")

type candidate struct {
	id      *ast.Ident
	literal *ast.BasicLit
	format  string
}

func findCandidates(info *types.Info, file *ast.File, wrapDirect bool) []candidate {
	var found []candidate
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		signature := info.Defs[fn.Name].Type().(*types.Signature)
		results := signature.Results()
		if results.Len() == 0 || !types.Identical(results.At(results.Len()-1).Type(), errorType) {
			continue
		}
		prefix := functionPrefix(fn.Name.Name, signature)
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.FuncLit:
				return false
			case *ast.IfStmt:
				if match, ok := matchReturn(info, prefix, node, wrapDirect); ok {
					found = append(found, match)
				}
			}
			return true
		})
	}
	return found
}

func functionPrefix(name string, signature *types.Signature) string {
	receiver := signature.Recv()
	if receiver == nil {
		return name
	}

	receiverType := types.Unalias(receiver.Type())
	if pointer, ok := receiverType.(*types.Pointer); ok {
		receiverType = types.Unalias(pointer.Elem())
	}

	named, ok := receiverType.(*types.Named)
	if !ok {
		return name
	}
	if _, ok := named.Underlying().(*types.Struct); ok {
		return named.Obj().Name() + "." + name
	}
	return name
}

func matchReturn(info *types.Info, prefix string, stmt *ast.IfStmt, wrapDirect bool) (candidate, bool) {
	if len(stmt.Body.List) != 1 {
		return candidate{}, false
	}
	ret, ok := stmt.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) == 0 {
		return candidate{}, false
	}
	cond, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.NEQ || usedIdent(info, cond.Y) != nilObject {
		return candidate{}, false
	}
	variable, ok := usedIdent(info, cond.X).(*types.Var)
	if !ok || !types.Identical(variable.Type(), errorType) {
		return candidate{}, false
	}

	switch value := ast.Unparen(ret.Results[len(ret.Results)-1]).(type) {
	case *ast.Ident:
		if wrapDirect && info.Uses[value] == variable {
			return candidate{id: value, format: strconv.Quote(prefix + ": %w")}, true
		}
	case *ast.CallExpr:
		if len(value.Args) != 2 || value.Ellipsis.IsValid() || usedIdent(info, value.Args[1]) != variable || !isErrorf(info, value.Fun) {
			return candidate{}, false
		}
		literal, ok := ast.Unparen(value.Args[0]).(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			return candidate{}, false
		}
		original, err := strconv.Unquote(literal.Value)
		if err == nil && supportedFormat(original) {
			return candidate{literal: literal, format: strconv.Quote(prefixedFormat(prefix, original))}, true
		}
	}
	return candidate{}, false
}

func usedIdent(info *types.Info, expr ast.Expr) types.Object {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return nil
	}
	return info.Uses[id]
}

func isErrorf(info *types.Info, expr ast.Expr) bool {
	var obj types.Object
	switch expr := ast.Unparen(expr).(type) {
	case *ast.SelectorExpr:
		obj = info.Uses[expr.Sel]
	case *ast.Ident:
		obj = info.Uses[expr]
	}
	fn, ok := obj.(*types.Func)
	return ok && fn.Name() == "Errorf" && fn.Pkg() != nil && fn.Pkg().Path() == "fmt" && fn.Pkg().Scope().Lookup("Errorf") == fn
}

func supportedFormat(format string) bool {
	hasVerb := false
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i == len(format) {
			return false
		}
		switch format[i] {
		case '%':
		case 'v', 'w':
			if hasVerb {
				return false
			}
			hasVerb = true
		default:
			return false
		}
	}
	return hasVerb
}

// prefixedFormat puts prefix in front of the original message so that its
// wording is kept, and makes the error verb %w. A message that already starts
// with the prefix is not prefixed again, and one that starts with only the
// function name gets the full prefix. A message that holds only the verb and
// separators is treated as having no text.
func prefixedFormat(prefix, original string) string {
	if strings.Trim(original, ": ") == "%v" || strings.Trim(original, ": ") == "%w" {
		original = "%w"
	}
	bare := prefix[strings.LastIndex(prefix, ".")+1:]
	switch {
	case hasPrefixFold(original, prefix+":"):
	case hasPrefixFold(original, prefix+" "):
		original = prefix + ":" + original[len(prefix):]
	case strings.HasPrefix(original, bare+":"):
		original = prefix + original[len(bare):]
	default:
		original = prefix + ": " + original
	}
	var b strings.Builder
	for i := 0; i < len(original); i++ {
		b.WriteByte(original[i])
		if original[i] != '%' {
			continue
		}
		i++
		if original[i] == 'v' {
			b.WriteByte('w')
		} else {
			b.WriteByte(original[i])
		}
	}
	return b.String()
}

// hasPrefixFold reports whether s starts with prefix, ignoring the case of the
// first letter, so that a type name written in lower camel case still counts.
func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:1], prefix[:1]) && s[1:len(prefix)] == prefix[1:]
}
