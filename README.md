# errfmt

[日本語](README.ja.md)

errfmt is a command-line tool that standardizes Go error messages by prefixing them with the name of the function or method that returns the error. Use `-check` in CI to detect changes that need to be applied.

## Installation

Install errfmt with Go. The minimum supported Go version is listed in [go.mod](go.mod).

```sh
go install github.com/UnagamiKanta/errfmt/cmd/errfmt@latest
```

Make sure the install directory is on your `PATH`. It is set by `GOBIN` and defaults to `$(go env GOPATH)/bin` when unset.

## Usage

Run these commands from the Go module you want to format.

```sh
errfmt -check ./...  # Report proposed changes
errfmt -w ./...      # Apply changes to source files
```

Specify exactly one of `-check` and `-w`. Positional arguments are Go package patterns and default to `.`. errfmt processes source and test files in the main module that are selected by the current build configuration. It skips generated files, files under `vendor`, and dependency modules.

| Exit code | Meaning |
| --- | --- |
| `0` | `-check` found no changes, or `-w` completed successfully. |
| `1` | `-check` found changes. It prints the file, line number, and before-and-after text to standard output without modifying any files. |
| `2` | An error occurred, for example while parsing arguments, loading packages, type-checking, or writing files. Details go to standard error. |

### Pin errfmt to your project

To use the same errfmt version locally and in CI, add it as a tool dependency from your module directory.

```sh
go get -tool github.com/UnagamiKanta/errfmt/cmd/errfmt@latest
go tool errfmt -check ./...
go tool errfmt -w ./...
```

Go records the selected version in your project's `go.mod`. Adding errfmt may raise your module's minimum Go version.

## Example

```go
func (r *Repository) FindUser(id string) (*User, error) {
    user, err := r.lookup(id)
    if err != nil {
        return nil, err
    }
    return user, nil
}
```

Running `-w` rewrites the error branch as shown below and adds the standard library’s `fmt` import if needed.

```go
if err != nil {
    return nil, fmt.Errorf("Repository.FindUser: %v", err)
}
```

For methods on structs, the prefix is `TypeName.MethodName` for both value and pointer receivers. For other methods and for functions, the prefix is the declared method or function name.

### What gets formatted

- errfmt looks for named functions and methods whose final result is an `error`. The body of the `if err != nil` branch must consist of a single `return`, and its last expression must return the same error variable or pass it to a matching `fmt.Errorf` call.
- A `fmt.Errorf` call matches when it uses a string literal containing exactly one unmodified `%v` or `%w` verb and the error variable is its only formatting argument. errfmt replaces the original message text and keeps the verb. For example, `fmt.Errorf("lookup failed: %w", err)` becomes `fmt.Errorf("Repository.FindUser: %w", err)`.
- Rewriting a direct return with `%v` creates a new error. This can change the results of equality comparisons and type assertions. If callers need to reach the original error with `errors.Is` or `errors.As`, write `fmt.Errorf("%w", err)` before running errfmt.

## Development

Run the test suite from the repository root.

```sh
go test ./...
```

## License

errfmt is licensed under the [MIT License](LICENSE).
