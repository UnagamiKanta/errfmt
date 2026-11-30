package example

func F(err error) error {
	fmt, errfmtstd := 0, 1
	_, _ = fmt, errfmtstd
	if err != nil { return err }
	return nil
}
