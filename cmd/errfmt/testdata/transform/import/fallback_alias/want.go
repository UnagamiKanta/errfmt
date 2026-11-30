package example

import errfmtstd2 "fmt"

func F(err error) error {
	fmt, errfmtstd := 0, 1
	_, _ = fmt, errfmtstd
	if err != nil { return errfmtstd2.Errorf("F: %v", err) }
	return nil
}
