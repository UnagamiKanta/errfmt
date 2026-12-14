package errfmt_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	errfmt "github.com/UnagamiKanta/errfmt/internal"
)

func TestAnalyzer(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), errfmt.Analyzer, "basic", "generated")
}

func TestAnalyzerWrapDirect(t *testing.T) {
	if err := errfmt.Analyzer.Flags.Set("wrap-direct", "true"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := errfmt.Analyzer.Flags.Set("wrap-direct", "false"); err != nil {
			t.Error(err)
		}
	})
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), errfmt.Analyzer, "direct", "nofmt", "nofmtblock", "nofmtgroups", "nofmtthird", "nofmtsingle3rd", "nolintfile", "nolintscope", "alias", "blank", "dot", "shadow")
}
