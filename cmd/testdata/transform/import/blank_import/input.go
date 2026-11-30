package example

import _ "fmt"

func F(err error) error {
	if err != nil { return err }
	return nil
}
