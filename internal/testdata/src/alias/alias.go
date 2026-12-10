package alias

import (
	"errors"
	f "fmt"
)

func Alias() error {
	err := errors.New("x")
	if err != nil {
		return err // want `error is returned without a prefix; wrap it with "Alias: %w"`
	}
	return nil
}

func Use() string { return f.Sprint(1) }
