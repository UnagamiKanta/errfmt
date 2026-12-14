//nolint:wrapcheck
package nolintfile

import "errors"

func A() error {
	err := errors.New("x")
	if err != nil {
		return err
	}
	return nil
}
