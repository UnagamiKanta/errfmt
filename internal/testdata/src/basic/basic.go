package basic

import (
	"errors"
	"fmt"
)

type Repository struct{}

func (r *Repository) FindUser(id string) (*int, error) {
	user, err := r.lookup(id)
	if err != nil {
		return nil, fmt.Errorf("lookup failed: %v", err) // want `error message should be "Repository.FindUser: lookup failed: %w"`
	}
	return user, nil
}

func (r Repository) Canonical(id string) error {
	err := errors.New(id)
	if err != nil {
		return fmt.Errorf("Repository.Canonical: %w", err)
	}
	return nil
}

func (r *Repository) lookup(id string) (*int, error) { return nil, nil }

func Plain() error {
	err := errors.New("x")
	if err != nil {
		return fmt.Errorf("x: %w", err) // want `error message should be "Plain: x: %w"`
	}
	return nil
}

func Literal() error {
	err := errors.New("x")
	f := func() error {
		if err != nil {
			return fmt.Errorf("closure: %v", err)
		}
		return nil
	}
	_ = f
	return nil
}

func Unsupported() error {
	err := errors.New("x")
	if err != nil {
		return fmt.Errorf("x: %s", err)
	}
	return nil
}

func Direct() error {
	err := errors.New("x")
	if err != nil {
		return err
	}
	return nil
}

func Raw() error {
	err := errors.New("x")
	if err != nil {
		return fmt.Errorf(`old: %v`, err) // want `error message should be "Raw: old: %w"`
	}
	return nil
}

func Percent() error {
	err := errors.New("x")
	if err != nil {
		return fmt.Errorf("100%% failed: %w", err) // want `error message should be "Percent: 100%% failed: %w"`
	}
	return nil
}

func PrefixedV() error {
	err := errors.New("x")
	if err != nil {
		return fmt.Errorf("PrefixedV: x: %v", err) // want `error message should be "PrefixedV: x: %w"`
	}
	return nil
}

func PrefixedW() error {
	err := errors.New("x")
	if err != nil {
		return fmt.Errorf("PrefixedW: x: %w", err)
	}
	return nil
}

func Separator() error {
	err := errors.New("x")
	if err != nil {
		return fmt.Errorf(": %w", err) // want `error message should be "Separator: %w"`
	}
	return nil
}

func Spaced() error {
	err := errors.New("x")
	if err != nil {
		return fmt.Errorf("Spaced failed: %w", err) // want `error message should be "Spaced: failed: %w"`
	}
	return nil
}

type Cache struct{}

func (c *Cache) Load() error {
	err := errors.New("x")
	if err != nil {
		return fmt.Errorf("cache.Load: x: %w", err)
	}
	return nil
}
