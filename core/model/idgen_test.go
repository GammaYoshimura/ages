package model

import (
	"encoding/json"
	"math"
	"testing"
)

func TestIDGenDeterminista(t *testing.T) {
	var generator IDGenerator
	if first, err := generator.Next(); first != 1 || err != nil {
		t.Fatalf("primer identificador = (%d, %v), se esperaba (1, nil)", first, err)
	}

	snapshot, err := json.Marshal(generator)
	if err != nil {
		t.Fatal(err)
	}
	var restored IDGenerator
	if err := json.Unmarshal(snapshot, &restored); err != nil {
		t.Fatal(err)
	}

	for expected := 2; expected <= 10; expected++ {
		first, err := generator.Next()
		if err != nil {
			t.Fatal(err)
		}
		second, err := restored.Next()
		if err != nil {
			t.Fatal(err)
		}
		if first != expected || second != expected {
			t.Fatalf("identificadores = (%d, %d), se esperaba %d en ambos", first, second, expected)
		}
	}
}

func TestIDGenAgotado(t *testing.T) {
	generator := IDGenerator(math.MaxInt)
	if _, err := generator.Next(); err == nil {
		t.Fatal("se esperaba un error al agotar el contador")
	}
	if generator != math.MaxInt {
		t.Fatal("agotar el contador modificó su estado")
	}
}
