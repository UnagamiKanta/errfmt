package example

// static int four(void) { return 4; }
import "C"

func F(err error) (int, error) {
	if err != nil { return int(C.four()), err }
	return 0, nil
}
