package example

import "fmt"

func lookupUser(err error) error {
	if err != nil { return fmt.Errorf("FindUser: %v", /* cause */ err) }
	return nil
}
