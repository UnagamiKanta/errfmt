package example

import "fmt"

func find(db interface{ Lookup() (*int, error) }) (*int, error) {
	value, err := db.Lookup()
	if err != nil { return nil, fmt.Errorf("find: %v", err) }
	return value, nil
}
