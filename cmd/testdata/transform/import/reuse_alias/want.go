package example

import standard "fmt"

func F(err error) error {
	_ = standard.Sprint(err)
	if err != nil { return standard.Errorf("F: %w", err) }
	return nil
}
