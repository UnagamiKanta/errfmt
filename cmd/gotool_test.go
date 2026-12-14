package main_test

import (
	"go/format"
	"strings"
	"testing"
)

// go vet and go fix analyze f.go twice, once in the package and once in its
// test variant, so a diagnostic or an edit must not be repeated.
func testGoVetAndGoFix(t *testing.T, bin string) {
	fixtures := "testdata/check_write_check"
	names := []string{"f.go", "internal_test.go", "external_test.go", "generated.go", "excluded.go"}
	formatted, err := format.Source([]byte(read(t, fixtures, "want.go")))
	if err != nil {
		t.Fatal(err)
	}
	want := string(formatted)
	setup := func(t *testing.T) string {
		dir := module(t)
		for _, name := range names {
			write(t, dir, name, read(t, fixtures, name))
		}
		return dir
	}
	assertUnchanged := func(t *testing.T, dir string) {
		t.Helper()
		for _, name := range names {
			assertFile(t, dir, name, read(t, fixtures, name))
		}
	}
	assertFixed := func(t *testing.T, dir string) {
		t.Helper()
		assertFile(t, dir, "f.go", want)
		assertFile(t, dir, "generated.go", read(t, fixtures, "generated.go"))
		assertFile(t, dir, "excluded.go", read(t, fixtures, "excluded.go"))
		for _, name := range []string{"Internal", "External"} {
			got := read(t, dir, strings.ToLower(name)+"_test.go")
			if !strings.Contains(got, name+": %w") {
				t.Errorf("%s test variant was not written: %s", name, got)
			}
		}
	}
	vet := "-vettool=" + bin
	fix := "-fixtool=" + bin

	t.Run("vet_reports_once", func(t *testing.T) {
		dir := setup(t)
		_, stderr := run(t, "go", dir, 1, "vet", vet, "-wrap-direct", ".")
		if strings.Count(stderr, "f.go:4") != 1 || !strings.Contains(stderr, "F: %w") {
			t.Fatalf("want one diagnostic for f.go:4:\n%s", stderr)
		}
		assertUnchanged(t, dir)
	})
	t.Run("fix_diff_writes_nothing", func(t *testing.T) {
		dir := setup(t)
		out, stderr := run(t, "go", dir, 1, "fix", fix, "-wrap-direct", "-diff", ".")
		if strings.Count(out, "f.go (new)") != 1 || strings.Count(out, `+		return fmt.Errorf("F: %w", err)`) != 1 {
			t.Fatalf("want one hunk for f.go:\nstdout: %s\nstderr: %s", out, stderr)
		}
		assertUnchanged(t, dir)
	})
	for _, args := range [][]string{{"fix", fix}, {"vet", vet, "-fix"}} {
		t.Run(args[0]+"_applies_once", func(t *testing.T) {
			dir := setup(t)
			run(t, "go", dir, 0, append(args, "-wrap-direct", ".")...)
			assertFixed(t, dir)
			out, stderr := run(t, "go", dir, 0, "vet", vet, "-wrap-direct", ".")
			if out != "" || stderr != "" {
				t.Fatalf("clean vet produced output: %q %q", out, stderr)
			}
			run(t, "go", dir, 0, append(args, "-wrap-direct", ".")...)
			assertFixed(t, dir)
		})
	}
	t.Run("fix_variant_name_conflict", func(t *testing.T) {
		dir := module(t)
		write(t, dir, "source.go", directReturnSource)
		write(t, dir, "source_test.go", "package example\n\nvar fmt = 1\n")
		run(t, "go", dir, 0, "fix", fix, "-wrap-direct", ".")
		assertFile(t, dir, "source.go", variantNameConflictWant)
		run(t, "go", dir, 0, "vet", vet, "-wrap-direct", ".")
	})
}
