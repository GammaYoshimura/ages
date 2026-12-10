package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"

	"edades/core/model"
	"edades/core/world"
)

const (
	terrainFixture = "core/testdata/terrenos.json"
	mapFixture     = "core/testdata/mapas/escenario-ficticio.json"
)

type terrainFixtureFile struct {
	Terrains []model.TerrainType `json:"terrenos"`
}

func render(repository fs.FS, output io.Writer) error {
	terrains, err := loadTerrains(repository, terrainFixture)
	if err != nil {
		return err
	}
	grid, err := world.LoadMap(repository, mapFixture, terrains)
	if err != nil {
		return err
	}
	for _, row := range grid {
		for _, tile := range row {
			glyph, ok := terrainGlyph(tile.Terrain.Type)
			if !ok {
				return fmt.Errorf("el visor no conoce el terreno de prueba %q", tile.Terrain.Type)
			}
			if _, err := fmt.Fprintf(output, "%c ", glyph); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(output); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(output, "A, B, C = terrenos ficticios de prueba")
	return err
}

func loadTerrains(repository fs.FS, path string) (map[string]model.Terrain, error) {
	encoded, err := fs.ReadFile(repository, path)
	if err != nil {
		return nil, fmt.Errorf("leer terrenos de prueba: %w", err)
	}
	var fixture terrainFixtureFile
	if err := json.Unmarshal(encoded, &fixture); err != nil {
		return nil, fmt.Errorf("decodificar terrenos de prueba: %w", err)
	}
	terrains := make(map[string]model.Terrain, len(fixture.Terrains))
	for _, definition := range fixture.Terrains {
		terrain, err := definition.Resolve()
		if err != nil {
			continue
		}
		terrains[terrain.Type] = terrain
	}
	return terrains, nil
}

func terrainGlyph(terrainID string) (rune, bool) {
	switch terrainID {
	case "terreno-ficticio-a":
		return 'A', true
	case "terreno-ficticio-b":
		return 'B', true
	case "terreno-ficticio-c":
		return 'C', true
	default:
		return 0, false
	}
}

func main() {
	if err := render(os.DirFS("."), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
