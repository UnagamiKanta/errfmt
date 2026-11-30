package errfmt

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Run executes the CLI and returns its exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("errfmt", flag.ContinueOnError)
	flags.SetOutput(stderr)
	check := flags.Bool("check", false, "report required changes")
	write := flags.Bool("w", false, "write required changes")
	wrapDirect := flags.Bool("wrap-direct", false, "also wrap direct error returns with %w")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *check == *write {
		fmt.Fprintln(stderr, "errfmt: specify exactly one of -check and -w")
		return 2
	}

	patterns := flags.Args()
	if len(patterns) == 0 {
		patterns = []string{"."}
	}
	code, err := run(patterns, *write, *wrapDirect, stdout)
	if err != nil {
		fmt.Fprintf(stderr, "errfmt: %v\n", err)
		return 2
	}
	return code
}

func run(patterns []string, write, wrapDirect bool, stdout io.Writer) (int, error) {
	sources, err := loadSources(patterns)
	if err != nil {
		return 2, err
	}
	plans, err := planSources(sources, wrapDirect)
	if err != nil {
		return 2, err
	}
	if len(plans) == 0 {
		return 0, nil
	}

	overlay := make(map[string][]byte, len(plans))
	for _, plan := range plans {
		overlay[plan.path] = plan.updated
	}
	if _, err := load(patterns, overlay, nil); err != nil {
		return 2, fmt.Errorf("validate changes: %w", err)
	}
	if write {
		if err := save(plans); err != nil {
			return 2, err
		}
		return 0, nil
	}
	for _, plan := range plans {
		line, offset := 1, 0
		for _, change := range plan.edits {
			line += bytes.Count(plan.original[offset:change.start], []byte("\n"))
			offset = change.start
			if _, err := fmt.Fprintf(stdout, "%s:%d: %q -> %q\n", plan.path, line, plan.original[change.start:change.end], change.text); err != nil {
				return 2, fmt.Errorf("report changes: %w", err)
			}
		}
	}
	return 1, nil
}

func save(plans []filePlan) error {
	temps := make([]string, 0, len(plans))
	defer func() {
		for _, temp := range temps {
			if temp != "" {
				os.Remove(temp)
			}
		}
	}()

	for _, plan := range plans {
		mode, err := verifyOriginal(plan)
		if err != nil {
			return err
		}
		temp, err := os.CreateTemp(filepath.Dir(plan.path), ".errfmt-*")
		if err != nil {
			return fmt.Errorf("prepare %s: %w", plan.path, err)
		}
		temps = append(temps, temp.Name())
		_, writeErr := temp.Write(plan.updated)
		modeErr := temp.Chmod(mode & (os.ModePerm | os.ModeSetuid | os.ModeSetgid | os.ModeSticky))
		closeErr := temp.Close()
		for _, err := range []error{writeErr, modeErr, closeErr} {
			if err != nil {
				return fmt.Errorf("prepare %s: %w", plan.path, err)
			}
		}
	}

	for i, plan := range plans {
		_, err := verifyOriginal(plan)
		if err == nil {
			err = os.Rename(temps[i], plan.path)
		}
		if err != nil {
			if i == 0 {
				return fmt.Errorf("save %s: %w", plan.path, err)
			}
			saved := make([]string, i)
			for j := range saved {
				saved[j] = plans[j].path
			}
			return fmt.Errorf("save %s: %w\nalready saved:\n%s", plan.path, err, strings.Join(saved, "\n"))
		}
		temps[i] = ""
	}
	return nil
}

func verifyOriginal(plan filePlan) (os.FileMode, error) {
	info, err := os.Lstat(plan.path)
	if err != nil {
		return 0, err
	}
	if !info.Mode().IsRegular() {
		return 0, fmt.Errorf("%s is not a regular file", plan.path)
	}
	src, err := os.ReadFile(plan.path)
	if err != nil {
		return 0, err
	}
	if !bytes.Equal(src, plan.original) {
		return 0, fmt.Errorf("%s changed since it was loaded", plan.path)
	}
	return info.Mode(), nil
}
