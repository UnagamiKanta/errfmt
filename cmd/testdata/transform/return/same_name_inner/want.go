package example

import "fmt"

func FindUser(err error) error {
	if err != nil {
		if err := err; err != nil { return fmt.Errorf("FindUser: %w", err) }
	}
	return nil
}
