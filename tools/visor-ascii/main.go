package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"

	"edades/core/model"
	"edades/core/rules"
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
	return renderWithMove(repository, output, false)
}

func renderWithMove(repository fs.FS, output io.Writer, moveUnit bool) error {
	terrains, err := loadTerrains(repository, terrainFixture)
	if err != nil {
		return err
	}
	grid, err := world.LoadMap(repository, mapFixture, terrains)
	if err != nil {
		return err
	}
	if moveUnit {
		var err error
		grid, err = moveFixtureUnit(grid, output)
		if err != nil {
			return err
		}
	}
	for _, row := range grid {
		for _, tile := range row {
			if tile.Occupant.Kind == model.OccupantUnit {
				if _, err := fmt.Fprint(output, "U "); err != nil {
					return err
				}
				continue
			}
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

func moveFixtureUnit(grid world.Grid, output io.Writer) (world.Grid, error) {
	state := model.NewState(42, model.Config{MovementDirections: model.FourMovementDirections})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}}
	state.Map = grid
	unit := model.Unit{ID: 1, Owner: 1, Position: model.Pos{Y: 1}, MovementPerTurn: 1, MovementLeft: 1}
	if err := model.AddUnit(&state, unit); err != nil {
		return nil, fmt.Errorf("colocar unidad de la demo: %w", err)
	}
	destination := model.Pos{X: 1, Y: 1}
	command := rules.Command{
		Type: "MOVER", PlayerID: 1, UnitID: &unit.ID, Destination: &destination, Sequence: 1,
	}
	result, events, err := rules.Apply(state, command)
	if err != nil {
		return nil, fmt.Errorf("aplicar MOVER de la demo: %w", err)
	}
	if len(events) != 1 {
		return nil, fmt.Errorf("MOVER de la demo generó %d eventos", len(events))
	}
	if _, err := fmt.Fprintf(output, "Unidad %d movida: (%d,%d) → (%d,%d); restante %d\n",
		unit.ID, events[0].From.X, events[0].From.Y, events[0].To.X, events[0].To.Y,
		result.Units[unit.ID].MovementLeft); err != nil {
		return nil, err
	}
	return result.Map, nil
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
	moveUnit := flag.Bool("mover", false, "aplica el movimiento del escenario ficticio")
	flag.Parse()
	if err := renderWithMove(os.DirFS("."), os.Stdout, *moveUnit); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
