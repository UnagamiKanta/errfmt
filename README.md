# errfmt

[日本語](README.ja.md)

errfmt is a command-line tool that standardizes Go error messages by prefixing them with the name of the function or method that returns the error. It is built on `golang.org/x/tools/go/analysis`, so it also runs under `go vet` and `go fix`.

## Installation

Install errfmt with Go. The minimum supported Go version is listed in [go.mod](go.mod).

```sh
go install github.com/UnagamiKanta/errfmt@latest
```

Make sure the install directory is on your `PATH`. It is set by `GOBIN` and defaults to `$(go env GOPATH)/bin` when unset.

## Usage

Run these commands from the Go module you want to format.

```sh
errfmt ./...        # Report proposed changes
errfmt -fix ./...    # Apply changes to source files
errfmt -fix -diff ./...  # Print the changes as a diff without writing
```

Positional arguments are Go package patterns. errfmt processes the source and test files of the packages you name that are selected by the current build configuration. It skips generated files, including cgo sources. Rewritten files are gofmt-formatted.

errfmt also works as a vet tool and a fix tool:

```sh
go vet -vettool=$(which errfmt) ./...
go fix -fixtool=$(which errfmt) ./...
```

| Exit code | Meaning |
| --- | --- |
| `0` | No changes are needed, or `-fix` applied them. |
| `1` | An error occurred, for example while loading or type-checking packages. Details go to standard error. |
| `2` | The command line is invalid. |
| `3` | Without `-fix`, changes are needed. The file, line and proposed message go to standard error. |

### Pin errfmt to your project

To use the same errfmt version locally and in CI, add it as a tool dependency from your module directory.

```sh
go get -tool github.com/UnagamiKanta/errfmt@latest
go tool errfmt ./...
go tool errfmt -fix ./...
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

With the default options, errfmt preserves this direct return. Running `errfmt -fix -wrap-direct` rewrites the error branch as shown below and adds the standard library’s `fmt` import if needed.

```go
if err != nil {
    return nil, fmt.Errorf("Repository.FindUser: %w", err)
}
```

For methods on structs, the prefix is `TypeName.MethodName` for both value and pointer receivers. For other methods and for functions, the prefix is the declared method or function name.

### What gets formatted

- errfmt looks for named functions and methods whose final result is an `error`. The body of the `if err != nil` branch must consist of a single `return`, and its last expression must return the same error variable or pass it to a matching `fmt.Errorf` call.
- A `fmt.Errorf` call matches when it uses a string literal containing exactly one unmodified `%v` or `%w` verb and the error variable is its only formatting argument. errfmt puts the function prefix in front of the original message, keeps the message text and uses `%w` for both input verbs. A message that already starts with the prefix is left as it is. A leading name that is an old or misspelled prefix is replaced by the current one: a dotted name such as `consumer.s3.Store.Del:` always is, and a name without a dot only when it is close to the function name, so wording such as `ping:` is kept. For example, `fmt.Errorf("lookup failed: %v", err)` becomes `fmt.Errorf("Repository.FindUser: lookup failed: %w", err)`.
- Converting an existing `%v` to `%w` exposes the cause to callers using `errors.Is` or `errors.As`.
- Add `-wrap-direct` to include direct error returns. The wrapper preserves the cause for `errors.Is` and `errors.As`, but changes the returned value and its concrete type. Keep direct returns for APIs that require an exact error value, such as `io.Reader` returning `io.EOF`. Direct returns covered by a `//nolint` comment that names `wrapcheck` (or no linter) are left alone, with the scope golangci-lint uses: the whole file above the package clause, the next node for a comment on its own line, or the line for a trailing comment.

## Development

Run the test suite from the repository root.

```sh
go test ./...
```

## License

errfmt is licensed under the [MIT License](LICENSE).
