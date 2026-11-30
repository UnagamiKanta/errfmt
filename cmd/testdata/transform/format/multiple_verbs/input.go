package example

import "fmt"

func FindUser(err error) error {
	if err != nil { return fmt.Errorf("%v %w", /* cause */ err) }
	return nil
}
