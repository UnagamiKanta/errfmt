package main_test

import (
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
	want := read(t, fixtures, "want.go")
	if err := os.Chmod(filepath.Join(dir, "f.go"), 0o640); err != nil {
		t.Fatal(err)
	}

	out, stderr := run(t, bin, dir, 1, "-check", "-wrap-direct")
	if stderr != "" || !strings.Contains(out, "f.go:4") || !strings.Contains(out, "F: %w") || !strings.Contains(out, "err") {
		t.Fatalf("unexpected diagnostics:\nstdout: %s\nstderr: %s", out, stderr)
	}
	if strings.Count(out, "f.go:4") != 1 {
		t.Fatalf("duplicate ordinary/test package diagnostic:\n%s", out)
	}
	for _, name := range names {
		assertFile(t, dir, name, read(t, fixtures, name))
	}
	run(t, bin, dir, 0, "-w", "-wrap-direct")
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
	out, stderr = run(t, bin, dir, 0, "-check", "-wrap-direct")
	if out != "" || stderr != "" {
		t.Fatalf("clean check produced output: %q %q", out, stderr)
	}
	run(t, bin, dir, 0, "-w", "-wrap-direct")
	assertFile(t, dir, "f.go", want)
}

func testErrorsPreventAnyWrite(t *testing.T, bin string) {
	dir := module(t)
	input := directReturnSource
	bad := "package broken\n\nvar _ = undefinedName\n"
	write(t, dir, "valid/valid.go", input)
	write(t, dir, "broken/broken.go", bad)
	for _, mode := range []string{"-check", "-w"} {
		out, stderr := run(t, bin, dir, 2, mode, "-wrap-direct", "./valid", "./broken")
		if out != "" || !strings.Contains(stderr, "broken.go:") || !strings.Contains(stderr, "undefinedName") {
			t.Fatalf("unexpected diagnostics: %q %q", out, stderr)
		}
		assertFile(t, dir, "valid/valid.go", input)
		assertFile(t, dir, "broken/broken.go", bad)
	}
	write(t, dir, "broken/broken.go", "package broken\nfunc (\n")
	_, stderr := run(t, bin, dir, 2, "-w", "-wrap-direct", "./...")
	if !strings.Contains(stderr, "broken.go:") {
		t.Fatalf("missing syntax error location: %q", stderr)
	}
	assertFile(t, dir, "valid/valid.go", input)
	for _, args := range [][]string{nil, {"-w", "-check"}, {"-bad"}, {"-check", "./doesnotexist"}} {
		out, stderr := run(t, bin, dir, 2, args...)
		if out != "" || stderr == "" {
			t.Fatalf("invalid arguments %v diagnostics: %q %q", args, out, stderr)
		}
	}
}
