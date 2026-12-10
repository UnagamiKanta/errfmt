package blank

import (
	"errors"
	_ "fmt"
)

func Blank() error {
	err := errors.New("x")
	if err != nil {
		return err // want `error is returned without a prefix; wrap it with "Blank: %w"`
	}
	return nil
}
