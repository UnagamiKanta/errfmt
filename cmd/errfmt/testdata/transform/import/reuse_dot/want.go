package example

import . "fmt"

func F(err error) error {
	_ = Sprint(err)
	if err != nil { return Errorf("F: %v", err) }
	return nil
}
