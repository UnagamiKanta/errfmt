package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	errfmt "github.com/UnagamiKanta/errfmt/internal"
)

func main() {
	singlechecker.Main(errfmt.Analyzer)
}
