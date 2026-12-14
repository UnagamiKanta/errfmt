package main_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "errfmt")
	build := exec.Command("go", "build", "-o", bin, "github.com/UnagamiKanta/errfmt")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build errfmt: %v\n%s", err, out)
	}

	tests := []struct {
		name string
		run  func(*testing.T, string)
	}{
		{"transformations", testTransformations},
		{"default_preserves_direct_returns", testDefaultPreservesDirectReturns},
		{"check_write_check", testCheckWriteCheck},
		{"broken_packages", testBrokenPackages},
		{"dependencies_and_vendor", testDependenciesAndVendor},
		{"test_variant_name_conflict", testVariantNameConflict},
		{"cgo_source_is_skipped", testCgoSourceIsSkipped},
		{"error_identity", testErrorIdentity},
		{"go_vet_and_go_fix", testGoVetAndGoFix},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			test.run(t, bin)
		})
	}
}

const directReturnSource = `package example

func F(err error) error {
	if err != nil {
		return err
	}
	return nil
}
`

func module(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "go.mod", "module example.test/fixture\n\ngo 1.26.0\n")
	return dir
}

func moduleEnv() []string {
	env := slices.DeleteFunc(os.Environ(), func(s string) bool {
		return strings.HasPrefix(s, "GOFLAGS=") || strings.HasPrefix(s, "GOWORK=")
	})
	return append(env, "GOWORK=off", "GOFLAGS=")
}

func run(t *testing.T, bin, dir string, want int, args ...string) (string, string) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = moduleEnv()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	got := 0
	if errors.As(err, &exit) {
		got = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("%v exit %d, want %d\nstdout: %s\nstderr: %s", args, got, want, &stdout, &stderr)
	}
	return stdout.String(), stderr.String()
}

func write(t *testing.T, dir, name, src string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(got)
}

func assertFile(t *testing.T, dir, name, want string) {
	t.Helper()
	if got := read(t, dir, name); got != want {
		t.Fatalf("%s:\ngot:\n%s\nwant:\n%s", name, got, want)
	}
}
