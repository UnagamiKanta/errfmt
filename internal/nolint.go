package errfmt

import (
	"bytes"
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

// nolintComment is a //nolint comment that disables wrapcheck.
type nolintComment struct {
	line    int
	ownLine bool
}

// wrapcheckDisabled tells whether wrapcheck is turned off for an identifier by
// a //nolint comment, the way golangci-lint scopes it: a comment above the
// package clause covers the file, a comment on its own line covers the node
// that starts on the next line, and a comment after code covers the nodes that
// start on its line.
type wrapcheckDisabled struct {
	fset     *token.FileSet
	file     *ast.File
	fileWide bool
	comments []nolintComment
}

func newWrapcheckDisabled(fset *token.FileSet, file *ast.File, src []byte) *wrapcheckDisabled {
	disabled := &wrapcheckDisabled{fset: fset, file: file}
	tokFile := fset.File(file.Pos())
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if !disablesWrapcheck(comment.Text) {
				continue
			}
			if comment.Pos() < file.Package {
				disabled.fileWide = true
				continue
			}
			offset := tokFile.Offset(comment.Pos())
			lineStart := bytes.LastIndexByte(src[:offset], '\n') + 1
			disabled.comments = append(disabled.comments, nolintComment{
				line:    tokFile.Line(comment.Pos()),
				ownLine: len(bytes.TrimSpace(src[lineStart:offset])) == 0,
			})
		}
	}
	return disabled
}

func (d *wrapcheckDisabled) disabled(id *ast.Ident) bool {
	if d.fileWide {
		return true
	}
	if len(d.comments) == 0 {
		return false
	}
	path, _ := astutil.PathEnclosingInterval(d.file, id.Pos(), id.End())
	for _, node := range path {
		if _, ok := node.(*ast.File); ok {
			continue
		}
		line := d.fset.Position(node.Pos()).Line
		for _, comment := range d.comments {
			if comment.ownLine && comment.line+1 == line || !comment.ownLine && comment.line == line {
				return true
			}
		}
	}
	return false
}

// disablesWrapcheck reports whether the comment is a //nolint directive that
// covers wrapcheck, either by naming it or by naming no linter.
func disablesWrapcheck(text string) bool {
	rest, ok := strings.CutPrefix(text, "//")
	if !ok {
		return false
	}
	rest, ok = strings.CutPrefix(strings.TrimSpace(rest), "nolint")
	if !ok {
		return false
	}
	if rest == "" || rest[0] == ' ' || strings.HasPrefix(rest, "//") {
		return true
	}
	list, ok := strings.CutPrefix(rest, ":")
	if !ok {
		return false
	}
	list, _, _ = strings.Cut(list, "//")
	for _, linter := range strings.Split(list, ",") {
		if strings.TrimSpace(linter) == "wrapcheck" {
			return true
		}
	}
	return false
}
