package example

func FindUser(err error) error {
	if err != nil {
		if err := err; err != nil { return err }
	}
	return nil
}
