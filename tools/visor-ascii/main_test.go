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
