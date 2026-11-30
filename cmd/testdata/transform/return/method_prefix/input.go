package example

import "fmt"

type UserRepo struct{}
type RepoAlias = UserRepo
type Store[T any] struct{}
type IDs []int
type Embedded struct{ UserRepo }

func (r UserRepo) FindUser(err error) error {
	if err != nil {
		return fmt.Errorf("FindUser: %w", err)
	}
	return nil
}

func (r *UserRepo) lookupUser(err error) error {
	if err != nil {
		return fmt.Errorf("repo.FindUser: %v", err)
	}
	return nil
}

func (RepoAlias) LookupAlias(err error) error {
	if err != nil {
		return err
	}
	return nil
}

func (s *Store[T]) get(err error) error {
	if err != nil {
		return err
	}
	return nil
}

func (IDs) FindUser(err error) error {
	if err != nil {
		return fmt.Errorf("old context: %w", err)
	}
	return nil
}

func FindUser(err error) error {
	if err != nil {
		return err
	}
	return nil
}
