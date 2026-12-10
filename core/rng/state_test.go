package rng_test

import (
	"encoding/json"
	"testing"

	"edades/core/rng"
)

func TestRNGRoundtrip(t *testing.T) {
	original := rng.New(42)
	for range 3 {
		original.Uint32()
	}

	encoded, err := json.Marshal(original.State())
	if err != nil {
		t.Fatal(err)
	}
	var state rng.State
	if err := json.Unmarshal(encoded, &state); err != nil {
		t.Fatal(err)
	}
	restored := rng.FromState(state)
	for index := range 12 {
		want := original.Uint32()
		if got := restored.Uint32(); got != want {
			t.Fatalf("valor %d después de restaurar = %#08x, se esperaba %#08x", index, got, want)
		}
	}
}
