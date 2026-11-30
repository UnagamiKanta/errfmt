package example

import standard "fmt"

func FindUser(err error) error {
	if err != nil { return standard.Errorf("%v", err) }
	return nil
}
