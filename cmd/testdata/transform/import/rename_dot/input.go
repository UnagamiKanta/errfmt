package example

import . "fmt"

func F(err error) error {
	_ = Sprint(err)
	Errorf := 0
	_ = Errorf
	if err != nil { return err }
	return nil
}
