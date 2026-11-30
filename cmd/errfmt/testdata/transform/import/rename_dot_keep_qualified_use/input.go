package example

import . "fmt"
import standard "fmt"

func F(err error) error {
	_ = Sprint(err)
	_ = standard.Sprint(err)
	Errorf, standard := 0, 1
	_, _ = Errorf, standard
	if err != nil { return err }
	return nil
}
