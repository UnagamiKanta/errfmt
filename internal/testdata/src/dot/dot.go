package dot

import (
	"errors"
	. "fmt"
)

func Dot() error {
	err := errors.New("x")
	if err != nil {
		return err // want `error is returned without a prefix; wrap it with "Dot: %w"`
	}
	return nil
}

func Use() string { return Sprint(1) }
