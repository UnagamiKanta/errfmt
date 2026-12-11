package nofmtgroups

import (
	"errors"

	"os"
)

var _ = os.Args

func A() error {
	err := errors.New("x")
	if err != nil {
		return err // want `error is returned without a prefix; wrap it with "A: %w"`
	}
	return nil
}
