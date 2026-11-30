package example

func FindUser(err error) error {
	other := err
	if err != nil { return other }
	return nil
}
