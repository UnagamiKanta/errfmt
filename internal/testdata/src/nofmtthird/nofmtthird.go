package nofmtthird

import (
	"errors"

	"example.com/dep"
)

var _ = errors.New

func A() error {
	err := dep.F()
	if err != nil {
		return err // want `error is returned without a prefix; wrap it with "A: %w"`
	}
	return nil
}
