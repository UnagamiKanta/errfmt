package example

import "fmt"

// static int four(void) { return 4; }
import "C"

func F(err error) (int, error) {
	if err != nil { return int(C.four()), fmt.Errorf("F: %v", err) }
	return 0, nil
}
