package example

import fmt "fmt"

func F(err error) error {
	_ = fmt.Sprint(err)
	Errorf := 0
	_ = Errorf
	if err != nil { return fmt.Errorf("F: %v", err) }
	return nil
}
