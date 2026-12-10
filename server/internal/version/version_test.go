package version

import "testing"

func TestVersion(t *testing.T) {
	if got := String(); got != "(devel)" {
		t.Errorf("String() = %q, se esperaba la versión de desarrollo", got)
	}
}
