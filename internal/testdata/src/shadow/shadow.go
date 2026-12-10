package shadow

import (
	"errors"
	"fmt"
)

func Shadow() error {
	err := errors.New("x")
	fmt := 1
	_ = fmt
	if err != nil {
		return err // want `error is returned without a prefix; wrap it with "Shadow: %w"`
	}
	return nil
}

func Use() string { return fmt.Sprint(1) }
