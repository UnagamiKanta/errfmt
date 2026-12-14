package nolintscope

import "errors"

func Trailing() error {
	err := errors.New("x")
	if err != nil {
		return err //nolint:wrapcheck
	}
	return nil
}

func OwnLine() error {
	err := errors.New("x")
	if err != nil {
		//nolint:wrapcheck
		return err
	}
	return nil
}

//nolint:wrapcheck
func Declaration() error {
	err := errors.New("x")
	if err != nil {
		return err
	}
	return nil
}

func Statement() error {
	err := errors.New("x")
	//nolint:wrapcheck
	if err != nil {
		return err
	}
	return nil
}

func Spaced() error {
	err := errors.New("x")
	if err != nil {
		return err //nolint: wrapcheck
	}
	return nil
}

func Listed() error {
	err := errors.New("x")
	if err != nil {
		return err //nolint:errcheck,wrapcheck // reason
	}
	return nil
}

func Bare() error {
	err := errors.New("x")
	if err != nil {
		return err //nolint
	}
	return nil
}

func OtherLinter() error {
	err := errors.New("x")
	if err != nil {
		//nolint:errcheck
		return err // want `error is returned without a prefix; wrap it with "OtherLinter: %w"`
	}
	return nil
}

func Plain() error {
	err := errors.New("x")
	if err != nil {
		return err // want `error is returned without a prefix; wrap it with "Plain: %w"`
	}
	return nil
}

func PreviousLine() error {
	err := errors.New("x") //nolint:wrapcheck
	if err != nil {
		return err // want `error is returned without a prefix; wrap it with "PreviousLine: %w"`
	}
	return nil
}
