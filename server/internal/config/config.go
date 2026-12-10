// Package config loads the game server's process configuration.
package config

import (
	"flag"
	"fmt"
	"io"
	"strconv"
)

type Mode string

const (
	ModeAll   Mode = "todo"
	ModeLobby Mode = "lobby"
	ModeMatch Mode = "partida"
)

type Config struct {
	Mode        Mode
	Address     string
	MemoryLimit string
	MaxProcs    int
	ShowVersion bool
}

func Load(args []string, lookupEnv func(string) (string, bool)) (Config, error) {
	config := Config{Mode: ModeAll, Address: ":8080", MaxProcs: 2}
	flags := flag.NewFlagSet("edades-server", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	mode := flags.String("modo", string(config.Mode), "módulo del servidor: todo, lobby o partida")
	address := flags.String("addr", config.Address, "dirección HTTP")
	showVersion := flags.Bool("version", false, "mostrar la versión")
	if err := flags.Parse(args); err != nil {
		return Config{}, fmt.Errorf("leer flags: %w", err)
	}
	switch Mode(*mode) {
	case ModeAll, ModeLobby, ModeMatch:
		config.Mode = Mode(*mode)
	default:
		return Config{}, fmt.Errorf("modo no válido %q (usa todo, lobby o partida)", *mode)
	}
	if *address == "" {
		return Config{}, fmt.Errorf("-addr no puede estar vacío")
	}
	config.Address = *address
	config.ShowVersion = *showVersion
	if lookupEnv != nil {
		if value, exists := lookupEnv("GOMEMLIMIT"); exists {
			config.MemoryLimit = value
		}
		if value, exists := lookupEnv("GOMAXPROCS"); exists {
			maxProcs, err := strconv.Atoi(value)
			if err != nil || maxProcs < 1 {
				return Config{}, fmt.Errorf("GOMAXPROCS no válido %q: debe ser un entero positivo", value)
			}
			config.MaxProcs = maxProcs
		}
	}
	return config, nil
}
