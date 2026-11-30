package example

import "fmt"

func FindUser(err error) error {
	errorf := fmt.Errorf
	if err != nil { return errorf("%v", err) }
	return nil
}
