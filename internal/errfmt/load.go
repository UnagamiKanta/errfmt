package errfmt

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/packages"
)

// x/tools v0.52.0 uses this load mode to type-check the original Go file
// that imports C together with cgo's type declarations. The default mode
// exposes rewritten build-cache files whose offsets cannot edit the original.
const typecheckCgo = packages.NeedModule >> 1

type sourceFile struct {
	path     string
	original []byte
	variants []typedFile
}

type typedFile struct {
	pkg  *packages.Package
	file *ast.File
	pos  *token.File
}

func load(patterns []string, overlay map[string][]byte, parse func(*token.FileSet, string, []byte) (*ast.File, error)) ([]*packages.Package, error) {
	pkgs, err := packages.Load(&packages.Config{
		Mode:      packages.LoadSyntax | packages.NeedModule | typecheckCgo,
		Tests:     true,
		Overlay:   overlay,
		ParseFile: parse,
	}, patterns...)
	if err != nil {
		return nil, err
	}
	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no packages matched %s", strings.Join(patterns, " "))
	}
	var problems []string
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		for _, err := range pkg.Errors {
			problems = append(problems, err.Error())
		}
	})
	if len(problems) != 0 {
		slices.Sort(problems)
		return nil, errors.New(strings.Join(slices.Compact(problems), "\n"))
	}
	return pkgs, nil
}

func loadSources(patterns []string) (map[string]*sourceFile, error) {
	out, err := exec.Command("go", "env", "GOMODCACHE").Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			return nil, fmt.Errorf("go env GOMODCACHE: %s", strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("go env GOMODCACHE: %w", err)
	}
	cache := strings.TrimSpace(string(out))
	if cache != "" {
		if resolved, err := filepath.EvalSymlinks(cache); err == nil {
			cache = resolved
		}
	}
	raw := make(map[*ast.File][]byte)
	var mu sync.Mutex
	pkgs, err := load(patterns, nil, func(fset *token.FileSet, path string, src []byte) (*ast.File, error) {
		file, err := parser.ParseFile(fset, path, src, parser.ParseComments|parser.SkipObjectResolution)
		if err == nil {
			mu.Lock()
			raw[file] = src
			mu.Unlock()
		}
		return file, err
	})
	if err != nil {
		return nil, err
	}

	files := make(map[string]*sourceFile)
	for _, pkg := range pkgs {
		if pkg.Module == nil || !pkg.Module.Main {
			continue
		}
		realModule, err := filepath.EvalSymlinks(pkg.Module.Dir)
		if err != nil {
			return nil, err
		}
		goFiles := make(map[string]bool, len(pkg.GoFiles))
		for _, path := range pkg.GoFiles {
			goFiles[path] = true
		}
		for _, file := range pkg.Syntax {
			pos := pkg.Fset.File(file.Pos())
			path := pos.Name()
			if !goFiles[path] || !moduleSource(pkg.Module.Dir, path) || ast.IsGenerated(file) {
				continue
			}
			info, err := os.Lstat(path)
			if err != nil {
				return nil, err
			}
			if !info.Mode().IsRegular() {
				continue
			}
			resolved, err := filepath.EvalSymlinks(path)
			if err != nil {
				return nil, err
			}
			if !moduleSource(realModule, resolved) || within(cache, resolved) {
				continue
			}
			src := files[path]
			if src == nil {
				src = &sourceFile{path: path, original: raw[file]}
				files[path] = src
			}
			src.variants = append(src.variants, typedFile{pkg: pkg, file: file, pos: pos})
		}
	}
	return files, nil
}

func moduleSource(module, path string) bool {
	rel, err := filepath.Rel(module, path)
	return err == nil && filepath.IsLocal(rel) && !slices.Contains(strings.Split(rel, string(filepath.Separator)), "vendor")
}

func within(root, path string) bool {
	if root == "" {
		return false
	}
	rel, err := filepath.Rel(root, path)
	return err == nil && filepath.IsLocal(rel)
}
