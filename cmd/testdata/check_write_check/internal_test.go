package sample

func Internal(err error) error {
	if err != nil { return err }
	return nil
}
