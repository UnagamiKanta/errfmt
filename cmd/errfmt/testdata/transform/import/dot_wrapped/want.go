package example

import . "fmt"

func F(err error) error {
	if err != nil { return (Errorf)(("F: %w"), (err)) }
	return nil
}
