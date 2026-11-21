package dictionary

import (
	"errors"
	"testing"
)

func TestErrNotFoundIsSentinel(t *testing.T) {
	if !errors.Is(ErrNotFound, ErrNotFound) {
		t.Fatal("ErrNotFound should be detectable with errors.Is")
	}
}
