package example

import first "fmt"
import second "fmt"

func F(err error) error {
	_ = first.Sprint(err)
	_ = second.Sprint(err)
	first := 0
	_ = first
	if err != nil { return second.Errorf("F: %w", err) }
	return nil
}
