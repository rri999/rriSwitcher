package flowerror

import (
	"errors"
	"fmt"
	"testing"
)

func TestExplain(t *testing.T) {
	cases := []struct{ in, want string }{
		{"write C:\\x\\Cookies: The process cannot access the file because it is being used by another process.", Locked},
		{"open C:\\x: Access is denied.", Denied},
		{"mkdir C:\\x: permission denied", Denied},
		{"registry write HKCU\\y: Access is denied.", Registry},
		{"login file not found: C:\\x: file does not exist", Incomplete},
		{"saved session for \"A\" is incomplete: boom", Incomplete},
		{"context deadline exceeded", Slow},
		{"Ce compte est indisponible.", "Ce compte est indisponible."},
	}
	for _, c := range cases {
		if got := Explain(errors.New(c.in)).Error(); got != c.want {
			t.Errorf("%q → %q", c.in, got)
		}
	}
}

func TestExplainKeepsCause(t *testing.T) {
	cause := fmt.Errorf("write x: %w", errors.New("Access is denied."))
	got := Explain(cause)
	if !errors.Is(got, errors.Unwrap(got)) || errors.Unwrap(got) != cause {
		t.Fatal("la cause d’origine doit rester accessible")
	}
	if Explain(got) != got {
		t.Fatal("un message déjà expliqué ne change pas")
	}
	if Explain(nil) != nil {
		t.Fatal("nil reste nil")
	}
}
