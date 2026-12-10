package example

import "fmt"

type UserRepo struct{}
type RepoAlias = UserRepo
type Store[T any] struct{}
type IDs []int
type Embedded struct{ UserRepo }

func (r UserRepo) FindUser(err error) error {
	if err != nil {
		return fmt.Errorf("UserRepo.FindUser: %w", err)
	}
	return nil
}

func (r *UserRepo) lookupUser(err error) error {
	if err != nil {
		return fmt.Errorf("UserRepo.lookupUser: repo.FindUser: %w", err)
	}
	return nil
}

func (RepoAlias) LookupAlias(err error) error {
	if err != nil {
		return fmt.Errorf("UserRepo.LookupAlias: %w", err)
	}
	return nil
}

func (s *Store[T]) get(err error) error {
	if err != nil {
		return fmt.Errorf("Store.get: %w", err)
	}
	return nil
}

func (IDs) FindUser(err error) error {
	if err != nil {
		return fmt.Errorf("FindUser: old context: %w", err)
	}
	return nil
}

func FindUser(err error) error {
	if err != nil {
		return fmt.Errorf("FindUser: %w", err)
	}
	return nil
}
