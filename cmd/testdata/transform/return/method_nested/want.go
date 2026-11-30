package example

import "fmt"

type repo[T any] struct{}

func (repo[T]) FindUser(err error, other error) (int, error) {
	if true {
		if err != nil { return 42 /* keep */, (/* keep */ fmt.Errorf("repo.FindUser: %w", err)) }
	}
	if other != nil { return 0, fmt.Errorf("repo.FindUser: %w", other) }
	return 1, nil
}
