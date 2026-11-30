package example

import "fmt"

func FindUser(err error) error {
	err = nil
	if err != nil { return fmt.Errorf("FindUser: %v", err) }
	return nil
}
