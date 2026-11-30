package example

func find(db interface{ Lookup() (*int, error) }) (*int, error) {
	value, err := db.Lookup()
	if err != nil { return nil, err }
	return value, nil
}
