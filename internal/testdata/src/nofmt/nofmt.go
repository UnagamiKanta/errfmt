package nofmt

import "errors"

func A() error {
	err := errors.New("x")
	if err != nil {
		return err // want `error is returned without a prefix; wrap it with "A: %w"`
	}
	return nil
}

func B() error {
	err := errors.New("x")
	if err != nil {
		return err // want `error is returned without a prefix; wrap it with "B: %w"`
	}
	return nil
}
