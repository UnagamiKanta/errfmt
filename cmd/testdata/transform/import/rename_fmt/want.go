package example

import errfmtstd "fmt"

func F(err error) error {
	_ = errfmtstd.Sprint(err)
	fmt := 0
	_ = fmt
	if err != nil { return errfmtstd.Errorf("F: %v", err) }
	return nil
}
