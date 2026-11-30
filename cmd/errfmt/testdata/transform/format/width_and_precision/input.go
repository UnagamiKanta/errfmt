package example

import "fmt"

func FindUser(err error) error {
	if err != nil { return fmt.Errorf("%2.1v", /* cause */ err) }
	return nil
}
