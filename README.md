# errfmt

[日本語](README.ja.md)

errfmt is a command-line tool that standardizes Go error messages by prefixing them with the name of the function or method that returns the error. Use `-check` in CI to detect changes that need to be applied.

## Installation

From the Go module you want to format, add errfmt as a tool dependency.

```sh
go get -tool github.com/UnagamiKanta/errfmt/cmd/errfmt@latest
```

This records the tool and its version in your project's `go.mod`. Adding errfmt may raise your module's minimum Go version to the one specified in errfmt's [go.mod](go.mod).

## Usage

Run these commands from your Go module.

```sh
go tool errfmt -check ./...  # Report proposed changes
go tool errfmt -w ./...      # Apply changes to source files
```

Specify exactly one of `-check` and `-w`. Positional arguments are Go package patterns and default to `.`. errfmt processes source and test files in the main module that are selected by the current build configuration. It skips generated files, files under `vendor`, and dependency modules.

| Exit code | Meaning |
| --- | --- |
| `0` | `-check` found no changes, or `-w` completed successfully. |
| `1` | `-check` found changes. It prints the file, line number, and before-and-after text to standard output without modifying any files. |
| `2` | An error occurred, for example while parsing arguments, loading packages, type-checking, or writing files. Details go to standard error. |

### Install a standalone binary

To use errfmt across projects, clone this repository and run `go install ./cmd/errfmt` from its root. Go installs the binary in `GOBIN`, which typically defaults to `$(go env GOPATH)/bin` when unset. With the binary on your `PATH`, run `errfmt -check ./...` or `errfmt -w ./...`.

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
