package main

import (
	"os"
	"strings"
	"testing"
)

func TestRenderASCII(t *testing.T) {
	var output strings.Builder
	if err := render(os.DirFS("../.."), &output); err != nil {
		t.Fatal(err)
	}
	const golden = "A B A \nA A C \nA, B, C = terrenos ficticios de prueba\n"
	if output.String() != golden {
		t.Fatalf("render() = %q, se esperaba %q", output.String(), golden)
	}
}

func TestVisorMover(t *testing.T) {
	var output strings.Builder
	if err := renderWithMove(os.DirFS("../.."), &output, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "Unidad 1 movida: (0,1) → (1,1); restante 0") {
		t.Fatalf("la demo no muestra el movimiento aplicado: %q", output.String())
	}
	if !strings.Contains(output.String(), "A U C") {
		t.Fatalf("el mapa no muestra la unidad en su nuevo destino: %q", output.String())
	}
}
