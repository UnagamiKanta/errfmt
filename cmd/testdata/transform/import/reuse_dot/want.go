package example

import . "fmt"

func F(err error) error {
	_ = Sprint(err)
	if err != nil { return Errorf("F: %w", err) }
	return nil
}
