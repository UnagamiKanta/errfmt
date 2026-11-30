package example
import ("errors"; "testing")

func TestIdentity(t *testing.T) {
	sentinel := errors.New("cause")
	if got := Direct(sentinel); errors.Is(got, sentinel) || got.Error() != "Direct: cause" {
		t.Fatalf("direct: %v", got)
	}
	if got := Wrapped(sentinel); !errors.Is(got, sentinel) || got.Error() != "Wrapped: cause" {
		t.Fatalf("wrapped: %v", got)
	}
}
