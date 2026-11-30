package example

import "fmt"

func FindUser(err error) error {
	if err != nil { return fmt.Errorf("FindUser: %v", /* cause */ err) }
	return nil
}
