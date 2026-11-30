package example

import "fmt"

func Direct(err error) error {
	if err != nil {
		return err
	}
	return nil
}

func Formatted(err error) error {
	if err != nil {
		return fmt.Errorf("Formatted: %v", err)
	}
	return nil
}

func Wrapped(err error) error {
	if err != nil {
		return fmt.Errorf("old: %w", err)
	}
	return nil
}
