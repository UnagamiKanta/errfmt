package example

type issue error

func F(e issue) error { if e != nil { return e }; return nil }
