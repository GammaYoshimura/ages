package model

import (
	"bytes"
	"math"
	"reflect"
	"testing"

	"edades/core/rng"
)

func TestCodecRoundtrip(t *testing.T) {
	state := cloneFixture()
	state.Seed = math.MaxUint64
	state.RNGState = rng.State(math.MaxUint64)
	state.Units[2] = Unit{ID: 2, Inventory: map[string]int{}}
	for _, original := range []GameState{{}, NewState(42, Config{}), state} {
		encoded := encodeSnapshotForTest(t, original)
		restored, err := DecodeState(encoded)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(restored, original) {
			t.Fatalf("restaurado = %+v, se esperaba %+v", restored, original)
		}
		if encodedAgain := encodeSnapshotForTest(t, restored); !bytes.Equal(encodedAgain, encoded) {
			t.Fatalf("la segunda codificación cambió los bytes: %s ≠ %s", encodedAgain, encoded)
		}
	}
}

func TestCodecBytesEstables(t *testing.T) {
	first := NewState(42, Config{})
	second := NewState(42, Config{})
	first.Units[2] = Unit{ID: 2}
	first.Units[11] = Unit{ID: 11}
	second.Units[11] = Unit{ID: 11}
	second.Units[2] = Unit{ID: 2}
	want := encodeSnapshotForTest(t, first)
	for range 25 {
		if got := encodeSnapshotForTest(t, second); !bytes.Equal(got, want) {
			t.Fatalf("el orden de inserción cambió la instantánea: %s ≠ %s", got, want)
		}
	}
}

func TestCodecRechazaInstantaneaInvalida(t *testing.T) {
	for _, invalid := range []string{
		`{"version":1,"estado":`,
		`{"version":1,"estado":null}`,
		`{"version":2,"estado":{}}`,
		`{"estado":{}}`,
	} {
		if _, err := DecodeState([]byte(invalid)); err == nil {
			t.Errorf("se aceptó una instantánea inválida: %s", invalid)
		}
	}
}

func encodeSnapshotForTest(t *testing.T, state GameState) []byte {
	t.Helper()
	encoded, err := EncodeState(state)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}
