package example

type issue = error

func fetch() issue { return nil }

func Look(err error) error {
	if e := fetch(); (e) != (nil) { return (e) } else { return err }
}
