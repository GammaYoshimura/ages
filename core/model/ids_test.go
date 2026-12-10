package model

import "testing"

func TestPosIgualdad(t *testing.T) {
	origin := Pos{X: 2, Y: 3}
	if same := (Pos{X: 2, Y: 3}); origin != same {
		t.Errorf("%v y %v deberían ser iguales", origin, same)
	}
	if different := (Pos{X: 3, Y: 2}); origin == different {
		t.Errorf("%v y %v deberían ser distintas", origin, different)
	}
}
