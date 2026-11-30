package main

import (
	"os"

	"github.com/UnagamiKanta/errfmt/internal"
)

func main() {
	os.Exit(errfmt.Run(os.Args[1:], os.Stdout, os.Stderr))
}
