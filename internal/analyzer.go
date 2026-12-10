package errfmt

import (
	"fmt"
	"go/ast"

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
		for _, match := range findCandidates(pass.TypesInfo, file, wrapDirect) {
			switch {
			case match.id != nil:
				pass.Report(analysis.Diagnostic{
					Pos:     match.id.Pos(),
					End:     match.id.End(),
					Message: fmt.Sprintf("error is returned without a prefix; wrap it with %s", match.format),
				})
			case match.literal.Value != match.format:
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
	}
	return nil, nil
}
