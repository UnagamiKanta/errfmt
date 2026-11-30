package main_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func testDependenciesAndVendor(t *testing.T, bin string) {
	dir := module(t)
	write(t, dir, "go.mod", "module example.test/fixture\n\ngo 1.26.0\n\nrequire example.test/dependency v0.0.0\nreplace example.test/dependency => ./dependency\n")
	input := directReturnSource
	dependency := strings.Replace(input, "package example", "package dependency", 1)
	write(t, dir, "dependency/go.mod", "module example.test/dependency\n\ngo 1.26.0\n")
	write(t, dir, "dependency/dependency.go", dependency)
	write(t, dir, "source.go", strings.Replace(input, "func F", "import dep \"example.test/dependency\"\n\nvar _ = dep.F\n\nfunc F", 1))
	cmd := exec.Command("go", "mod", "vendor")
	cmd.Dir = dir
	cmd.Env = moduleEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vendor fixture: %v\n%s", err, out)
	}
	run(t, bin, dir, 0, "-w", "-wrap-direct", ".", "example.test/dependency")
	assertFile(t, dir, "dependency/dependency.go", dependency)
	assertFile(t, dir, "vendor/example.test/dependency/dependency.go", dependency)
	if got := read(t, dir, "source.go"); !strings.Contains(got, "fmt.Errorf(\"F: %w\", err)") {
		t.Fatalf("main package was not edited: %s", got)
	}
}

func testModuleCache(t *testing.T, bin string) {
	dir := module(t)
	t.Setenv("GOMODCACHE", filepath.Dir(dir))
	input := directReturnSource
	write(t, dir, "source.go", input)
	run(t, bin, dir, 0, "-w", "-wrap-direct")
	assertFile(t, dir, "source.go", input)
}

func testVariantNameConflict(t *testing.T, bin string) {
	dir := module(t)
	write(t, dir, "source.go", directReturnSource)
	write(t, dir, "source_test.go", "package example\n\nvar fmt = 1\n")
	run(t, bin, dir, 0, "-w", "-wrap-direct")
	want := `package example

import errfmtstd "fmt"

func F(err error) error {
	if err != nil {
		return errfmtstd.Errorf("F: %w", err)
	}
	return nil
}
`
	assertFile(t, dir, "source.go", want)
	run(t, bin, dir, 0, "-check", "-wrap-direct")
}

func testCgoSource(t *testing.T, bin string) {
	cmd := exec.Command("go", "env", "CGO_ENABLED")
	value, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(value)) != "1" {
		t.Skip("cgo is disabled")
	}
	dir := module(t)
	input := read(t, "testdata/cgo", "input.go")
	write(t, dir, "source.go", input)
	run(t, bin, dir, 1, "-check", "-wrap-direct")
	assertFile(t, dir, "source.go", input)
	run(t, bin, dir, 0, "-w", "-wrap-direct")
	want := read(t, "testdata/cgo", "want.go")
	assertFile(t, dir, "source.go", want)
	run(t, bin, dir, 0, "-check", "-wrap-direct")
}
