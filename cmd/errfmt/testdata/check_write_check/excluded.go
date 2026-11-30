//go:build errfmt_test_disabled

package sample

func Excluded(err error) error {
	if err != nil { return err }
	return nil
}
