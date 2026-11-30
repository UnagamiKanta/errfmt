package example

type formatter struct{}

func (formatter) Errorf(_ string, e error) error { return e }

func F(e error) error {
	fmt := formatter{}
	if e != nil { return fmt.Errorf("%v", e) }
	return nil
}
