package example

import "fmt"

func FindUser(err error) error {
	if err != nil { return fmt.Errorf("%s", /* cause */ err) }
	return nil
}
