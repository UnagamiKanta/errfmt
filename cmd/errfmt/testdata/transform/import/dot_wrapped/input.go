package example

import . "fmt"

func F(err error) error {
	if err != nil { return (Errorf)(("%w"), (err)) }
	return nil
}
