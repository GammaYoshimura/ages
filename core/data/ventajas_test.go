package data_test

import (
	"testing"

	"edades/core/data"
)

func TestVentajasCargaYConsulta(t *testing.T) {
	definitions, err := data.Load(fixtureFS(t))
	if err != nil {
		t.Fatal(err)
	}
	table := data.NewAdvantageTable(definitions.Advantages)
	if got, err := table.Multiplier("unidad-ficticia-a", "unidad-ficticia-b"); err != nil || got != 1.5 {
		t.Fatalf("multiplicador ficticio = %v, %v; se esperaba 1.5", got, err)
	}
	if _, err := table.Multiplier("unidad-desconocida", "unidad-ficticia-b"); err == nil {
		t.Fatal("se aceptó un tipo atacante desconocido")
	}
	if _, err := table.Multiplier("unidad-ficticia-a", "unidad-desconocida"); err == nil {
		t.Fatal("se aceptó un tipo defensor desconocido")
	}
}

func TestVentajaPendienteNoSeConvierteEnCero(t *testing.T) {
	table := data.NewAdvantageTable(map[string]map[string]*float64{
		"unidad-ficticia-a": {"unidad-ficticia-b": nil},
	})
	if _, err := table.Multiplier("unidad-ficticia-a", "unidad-ficticia-b"); err == nil {
		t.Fatal("un multiplicador pendiente debe producir un error")
	}
}
