package direct

import (
	"errors"
	"fmt"
)

func Direct() error {
	err := errors.New("x")
	if err != nil {
		return err // want `error is returned without a prefix; wrap it with "Direct: %w"`
	}
	return nil
}

func Use() string { return fmt.Sprint(1) }
