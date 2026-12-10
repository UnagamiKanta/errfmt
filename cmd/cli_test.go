package main_test

import (
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testCheckWriteCheck(t *testing.T, bin string) {
	dir := module(t)
	fixtures := "testdata/check_write_check"
	names := []string{"f.go", "internal_test.go", "external_test.go", "generated.go", "excluded.go"}
	for _, name := range names {
		write(t, dir, name, read(t, fixtures, name))
	}
	// The driver gofmts the files it rewrites.
	formatted, err := format.Source([]byte(read(t, fixtures, "want.go")))
	if err != nil {
		t.Fatal(err)
	}
	want := string(formatted)
	if err := os.Chmod(filepath.Join(dir, "f.go"), 0o640); err != nil {
		t.Fatal(err)
	}

	out, stderr := run(t, bin, dir, 3, "-wrap-direct", ".")
	if out != "" || !strings.Contains(stderr, "f.go:4") || !strings.Contains(stderr, "F: %w") {
		t.Fatalf("unexpected diagnostics:\nstdout: %s\nstderr: %s", out, stderr)
	}
	if strings.Count(stderr, "f.go:4") != 1 {
		t.Fatalf("duplicate ordinary/test package diagnostic:\n%s", stderr)
	}
	for _, name := range names {
		assertFile(t, dir, name, read(t, fixtures, name))
	}
	run(t, bin, dir, 0, "-fix", "-wrap-direct", ".")
	assertFile(t, dir, "f.go", want)
	info, err := os.Stat(filepath.Join(dir, "f.go"))
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("file permission: %v, %v", info, err)
	}
	assertFile(t, dir, "generated.go", read(t, fixtures, "generated.go"))
	assertFile(t, dir, "excluded.go", read(t, fixtures, "excluded.go"))
	for _, name := range []string{"Internal", "External"} {
		got := read(t, dir, strings.ToLower(name)+"_test.go")
		if !strings.Contains(got, name+": %w") {
			t.Errorf("%s test variant was not written: %s", name, got)
		}
	}
	out, stderr = run(t, bin, dir, 0, "-wrap-direct", ".")
	if out != "" || stderr != "" {
		t.Fatalf("clean check produced output: %q %q", out, stderr)
	}
	run(t, bin, dir, 0, "-fix", "-wrap-direct", ".")
	assertFile(t, dir, "f.go", want)
}

func testBrokenPackages(t *testing.T, bin string) {
	dir := module(t)
	write(t, dir, "valid/valid.go", directReturnSource)
	write(t, dir, "broken/broken.go", "package broken\n\nvar _ = undefinedName\n")
	for _, args := range [][]string{{"-wrap-direct", "./..."}, {"-fix", "-wrap-direct", "./..."}} {
		out, stderr := run(t, bin, dir, 1, args...)
		if out != "" || !strings.Contains(stderr, "broken.go:") || !strings.Contains(stderr, "undefinedName") {
			t.Fatalf("unexpected diagnostics for %v: %q %q", args, out, stderr)
		}
	}
	write(t, dir, "broken/broken.go", "package broken\nfunc (\n")
	_, stderr := run(t, bin, dir, 1, "-fix", "-wrap-direct", "./...")
	if !strings.Contains(stderr, "broken.go:") {
		t.Fatalf("missing syntax error location: %q", stderr)
	}
	for _, args := range [][]string{{"-bad"}, {"./doesnotexist"}} {
		if _, stderr := run(t, bin, dir, wantExit(args), args...); stderr == "" {
			t.Fatalf("invalid arguments %v produced no diagnostics", args)
		}
	}
}

func wantExit(args []string) int {
	if args[0] == "-bad" {
		return 2
	}
	return 1
}
