package main_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

func testTransformations(t *testing.T, bin string) {
	dir := module(t)
	inputs, err := filepath.Glob("testdata/transform/*/*/input.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(inputs) == 0 {
		t.Fatal("no transformation fixtures found")
	}

	type fixture struct {
		name string
		want string
	}
	fixtures := make([]fixture, 0, len(inputs))
	for _, path := range inputs {
		caseDir := filepath.Dir(path)
		group := filepath.Base(filepath.Dir(caseDir))
		name := filepath.Join(group, filepath.Base(caseDir))
		input := read(t, caseDir, "input.go")
		write(t, dir, filepath.Join(name, "input.go"), input)

		// Cases without want.go must remain byte-for-byte unchanged.
		want, err := os.ReadFile(filepath.Join(caseDir, "want.go"))
		if errors.Is(err, os.ErrNotExist) {
			want = []byte(input)
		} else if err != nil {
			t.Fatal(err)
		}
		fixtures = append(fixtures, fixture{name, string(want)})
	}

	run(t, bin, dir, 0, "-w", "-wrap-direct", "./...")
	for _, fixture := range fixtures {
		t.Run(filepath.ToSlash(fixture.name), func(t *testing.T) {
			assertFile(t, dir, filepath.Join(fixture.name, "input.go"), fixture.want)
		})
	}
	run(t, bin, dir, 0, "-check", "-wrap-direct", "./...")
}

func testDefaultPreservesDirectReturns(t *testing.T, bin string) {
	dir := module(t)
	fixtures := []string{"return/direct", "return/lookup"}
	for _, fixture := range fixtures {
		input := read(t, filepath.Join("testdata/transform", fixture), "input.go")
		write(t, dir, filepath.Join(fixture, "input.go"), input)
	}
	for _, mode := range []string{"-check", "-w"} {
		stdout, stderr := run(t, bin, dir, 0, mode, "./...")
		if stdout != "" || stderr != "" {
			t.Fatalf("%s produced output: %q %q", mode, stdout, stderr)
		}
		for _, fixture := range fixtures {
			input := read(t, filepath.Join("testdata/transform", fixture), "input.go")
			assertFile(t, dir, filepath.Join(fixture, "input.go"), input)
		}
	}
}

func testErrorIdentity(t *testing.T, bin string) {
	for _, test := range []struct {
		name          string
		directMessage string
		options       []string
	}{
		{name: "default", directMessage: "cause"},
		{name: "wrap_direct", directMessage: "Direct: cause", options: []string{"-wrap-direct"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := module(t)
			write(t, dir, "source.go", read(t, "testdata/error_identity", "source.go"))
			write(t, dir, "source_test.go", read(t, "testdata/error_identity", "source_test.go"))
			write(t, dir, "expectation_test.go", "package example\nconst directMessage = "+strconv.Quote(test.directMessage)+"\n")
			run(t, bin, dir, 1, append([]string{"-check"}, test.options...)...)
			run(t, bin, dir, 0, append([]string{"-w"}, test.options...)...)
			run(t, bin, dir, 0, append([]string{"-check"}, test.options...)...)
			cmd := exec.Command("go", "test", ".")
			cmd.Dir = dir
			cmd.Env = moduleEnv()
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("test rewritten package: %v\n%s", err, out)
			}
		})
	}
}
