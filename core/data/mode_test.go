package data_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"edades/core/data"
)

func TestModoRelease(t *testing.T) {
	dir := fixtureFS(t)
	if _, err := data.LoadRelease(dir); err != nil {
		t.Fatalf("los catálogos ficticios completos deberían ser válidos: %v", err)
	}
	dir["terrenos.json"].Data = []byte(`{
  "completo": true,
  "terrenos": [{"id":"terreno-ficticio-a","costeMovimiento":null,"transitable":true,"bonusDefensa":0}]
}`)
	dir["recursos.json"].Data = []byte(`{"completo":false,"recursos":[]}`)
	definitions, err := data.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"terrenos.json#/terrenos/0/costeMovimiento", "recursos.json#/completo"}
	if !slices.Equal(definitions.Pending, want) {
		t.Fatalf("avisos = %v, se esperaban %v", definitions.Pending, want)
	}
	_, err = data.LoadRelease(dir)
	if err == nil || !strings.Contains(err.Error(), strings.Join(want, ", ")) {
		t.Fatalf("release debería enumerar todos los pendientes, se obtuvo %v", err)
	}
}

func TestModoReleaseCatalogosDelProyecto(t *testing.T) {
	dir := os.DirFS("../../data")
	definitions, err := data.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = data.LoadRelease(dir)
	if len(definitions.Pending) == 0 {
		if err != nil {
			t.Fatalf("catálogos completos rechazados en release: %v", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), strings.Join(definitions.Pending, ", ")) {
		t.Fatalf("se esperaba un error de release enumerando %v, se obtuvo %v", definitions.Pending, err)
	}
}
