package example

import "fmt"

func lookupUser(err error) error {
	if err != nil { return fmt.Errorf("lookupUser: FindUser: %w", /* cause */ err) }
	return nil
}
