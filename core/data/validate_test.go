package data_test

import (
	"strings"
	"testing"

	"edades/core/data"
)

func TestValidacionErrores(t *testing.T) {
	dir := fixtureFS(t)
	dir["terrenos.json"].Data = []byte(`{
  "completo": false,
  "terrenos": [{"id":"terreno-ficticio-a","costeMovimiento":"mal","transitable":true,"bonusDefensa":null}]
}`)
	_, err := data.Load(dir)
	if err == nil || !strings.Contains(err.Error(), "terrenos.json") || !strings.Contains(err.Error(), "/terrenos/0/costeMovimiento") {
		t.Fatalf("se esperaba un error con la ruta del coste de movimiento, se obtuvo %v", err)
	}
}
