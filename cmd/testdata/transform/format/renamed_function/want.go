package example

import "fmt"

func lookupUser(err error) error {
	if err != nil { return fmt.Errorf("lookupUser: %w", /* cause */ err) }
	return nil
}
