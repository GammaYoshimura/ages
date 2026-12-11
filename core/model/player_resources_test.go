package model_test

import (
	"errors"
	"math"
	"testing"

	"edades/core/model"
)

func TestRecursos(t *testing.T) {
	player := model.Player{}
	if err := player.AddResource("recurso-ficticio", 4); err != nil {
		t.Fatal(err)
	}
	if err := player.AddResource("recurso-ficticio", 3); err != nil {
		t.Fatal(err)
	}
	if got := player.Resources["recurso-ficticio"]; got != 7 {
		t.Fatalf("saldo tras sumar = %d, se esperaba 7", got)
	}
	if err := player.RemoveResource("recurso-ficticio", 5); err != nil {
		t.Fatal(err)
	}
	if got := player.Resources["recurso-ficticio"]; got != 2 {
		t.Fatalf("saldo tras restar = %d, se esperaba 2", got)
	}
	if err := player.RemoveResource("recurso-ficticio", 3); !errors.Is(err, model.ErrInsufficientResources) {
		t.Fatalf("restar más del saldo: error = %v", err)
	}
	if got := player.Resources["recurso-ficticio"]; got != 2 {
		t.Fatalf("el saldo cambió al fallar la resta: %d", got)
	}
	if err := player.AddResource("otro-recurso", math.MaxInt); err != nil {
		t.Fatal(err)
	}
	if err := player.AddResource("otro-recurso", 1); !errors.Is(err, model.ErrResourceOverflow) {
		t.Fatalf("sumar por encima de MaxInt: error = %v", err)
	}
	if err := player.AddResource("", 1); !errors.Is(err, model.ErrInvalidResourceAmount) {
		t.Fatalf("identificador vacío: error = %v", err)
	}
	if err := player.RemoveResource("recurso-ficticio", 0); !errors.Is(err, model.ErrInvalidResourceAmount) {
		t.Fatalf("cantidad cero: error = %v", err)
	}
}
