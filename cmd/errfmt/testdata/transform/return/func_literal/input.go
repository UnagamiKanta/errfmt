package example

func FindUser(err error) error {
	return func() error { if err != nil { return err }; return nil }()
	return nil
}
