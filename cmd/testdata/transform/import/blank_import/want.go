package example

import "fmt"

func F(err error) error {
	if err != nil { return fmt.Errorf("F: %w", err) }
	return nil
}
