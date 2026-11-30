package example

import "fmt"

type issue = error

func fetch() issue { return nil }

func Look(err error) error {
	if e := fetch(); (e) != (nil) { return (fmt.Errorf("Look: %w", e)) } else { return err }
}
