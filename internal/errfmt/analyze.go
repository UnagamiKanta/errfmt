package errfmt

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
)

var errorType = types.Universe.Lookup("error").Type()
var nilObject = types.Universe.Lookup("nil")

type candidate struct {
	id      *ast.Ident
	literal *ast.BasicLit
	format  string
}

func candidates(file typedFile) []candidate {
	info := file.pkg.TypesInfo
	var found []candidate
	for _, decl := range file.file.Decls {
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
				if match, ok := matchReturn(info, prefix, node); ok {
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

func matchReturn(info *types.Info, prefix string, stmt *ast.IfStmt) (candidate, bool) {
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
		if info.Uses[value] == variable {
			return candidate{id: value, format: strconv.Quote(prefix + ": %v")}, true
		}
	case *ast.CallExpr:
		if len(value.Args) != 2 || value.Ellipsis.IsValid() || usedIdent(info, value.Args[1]) != variable || !isErrorf(info, value.Fun) {
			return candidate{}, false
		}
		literal, ok := ast.Unparen(value.Args[0]).(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			return candidate{}, false
		}
		format, err := strconv.Unquote(literal.Value)
		if err == nil {
			if verb := formatVerb(format); verb != 0 {
				return candidate{literal: literal, format: strconv.Quote(prefix + ": %" + string(verb))}, true
			}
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

func formatVerb(format string) byte {
	var verb byte
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i == len(format) {
			return 0
		}
		switch format[i] {
		case '%':
		case 'v', 'w':
			if verb != 0 {
				return 0
			}
			verb = format[i]
		default:
			return 0
		}
	}
	return verb
}
