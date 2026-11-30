package example

import fmt "fmt"
import standard "fmt"

func F(err error) error {
	_ = fmt.Sprint(err)
	_ = standard.Sprint(err)
	Errorf, standard := 0, 1
	_, _ = Errorf, standard
	if err != nil { return fmt.Errorf("F: %w", err) }
	return nil
}
