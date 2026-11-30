package example

import "fmt"

func FindUser(err error) error {
	if err != nil { return fmt.Errorf("load active user: %w", /* cause */ err) }
	return nil
}
