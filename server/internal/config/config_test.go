package config_test

import (
	"testing"

	"edades/server/internal/config"
)

func TestConfig(t *testing.T) {
	env := map[string]string{"GOMEMLIMIT": "600MiB", "GOMAXPROCS": "2"}
	lookup := func(key string) (string, bool) { value, exists := env[key]; return value, exists }
	got, err := config.Load([]string{"-modo=partida", "-addr=127.0.0.1:9090"}, lookup)
	if err != nil {
		t.Fatal(err)
	}
	if got.Mode != config.ModeMatch || got.Address != "127.0.0.1:9090" || got.MemoryLimit != "600MiB" || got.MaxProcs != 2 {
		t.Fatalf("configuración = %+v", got)
	}
}

func TestConfigModoInvalido(t *testing.T) {
	if _, err := config.Load([]string{"-modo=desconocido"}, nil); err == nil {
		t.Fatal("se aceptó un modo desconocido")
	}
}

func TestConfigGOMAXPROCSInvalido(t *testing.T) {
	lookup := func(string) (string, bool) { return "cero", true }
	if _, err := config.Load(nil, lookup); err == nil {
		t.Fatal("se aceptó GOMAXPROCS no numérico")
	}
}
