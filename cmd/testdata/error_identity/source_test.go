package example

import (
	"errors"
	"testing"
)

type causeError struct{ message string }

func (e *causeError) Error() string { return e.message }

func TestIdentity(t *testing.T) {
	cause := &causeError{message: "cause"}
	direct := Direct(cause)
	for _, test := range []struct {
		name string
		got  error
		want string
	}{
		{"Formatted", Formatted(cause), "Formatted: cause"},
		{"Wrapped", Wrapped(cause), "Wrapped: old: cause"},
		{"Direct", direct, directMessage},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.got.Error() != test.want || !errors.Is(test.got, cause) {
				t.Fatalf("got %v, want %q wrapping the original cause", test.got, test.want)
			}
			var matched *causeError
			if !errors.As(test.got, &matched) || matched != cause {
				t.Fatalf("errors.As(%v, &matched) matched %v, want %v", test.got, matched, cause)
			}
		})
	}
	if directMessage == "cause" && direct != cause {
		t.Fatalf("Direct returned %v, want original error instance %v", direct, cause)
	}
}
