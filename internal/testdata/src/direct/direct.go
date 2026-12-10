package direct

import "errors"

func Direct() error {
	err := errors.New("x")
	if err != nil {
		return err // want `error is returned without a prefix; wrap it with "Direct: %w"`
	}
	return nil
}
