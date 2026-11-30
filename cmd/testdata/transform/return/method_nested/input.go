package example

type repo[T any] struct{}

func (repo[T]) FindUser(err error, other error) (int, error) {
	if true {
		if err != nil { return 42 /* keep */, (/* keep */ err) }
	}
	if other != nil { return 0, other }
	return 1, nil
}
