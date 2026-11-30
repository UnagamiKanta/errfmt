package example

import "fmt"

func FindUser(err error) error {
	if err != nil { return fmt.Errorf("user %d: %w", 10, /* cause */ err) }
	return nil
}
