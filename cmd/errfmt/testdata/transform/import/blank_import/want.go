package example

import "fmt"

func F(err error) error {
	if err != nil { return fmt.Errorf("F: %v", err) }
	return nil
}
