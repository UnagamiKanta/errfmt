package example

import "fmt"

func F(err error) error {
	_ = fmt.Sprint(err)
	fmt := 0
	_ = fmt
	if err != nil { return err }
	return nil
}
