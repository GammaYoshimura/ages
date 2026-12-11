package world

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"

	"edades/core/model"
)

type mapDefinition struct {
	Terrains  [][]string          `json:"terrenos"`
	Resources [][]*model.Resource `json:"recursos,omitempty"`
}

// LoadMap carga un mapa rectangular y resuelve sus terrenos con el catálogo indicado.
func LoadMap(dir fs.FS, path string, terrains map[string]model.Terrain) (Grid, error) {
	encoded, err := fs.ReadFile(dir, path)
	if err != nil {
		return nil, fmt.Errorf("leer mapa %s: %w", path, err)
	}
	var definition mapDefinition
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&definition); err != nil {
		return nil, fmt.Errorf("leer JSON del mapa %s: %w", path, err)
	}
	if len(definition.Terrains) == 0 || len(definition.Terrains[0]) == 0 {
		return nil, fmt.Errorf("el mapa %s no contiene casillas", path)
	}
	width := len(definition.Terrains[0])
	if len(definition.Resources) != 0 && len(definition.Resources) != len(definition.Terrains) {
		return nil, fmt.Errorf("mapa %s: recursos tiene %d filas, se esperaban %d", path, len(definition.Resources), len(definition.Terrains))
	}
	grid, err := NewGrid(width, len(definition.Terrains))
	if err != nil {
		return nil, err
	}
	for y, row := range definition.Terrains {
		if len(row) != width {
			return nil, fmt.Errorf("mapa %s: fila %d tiene %d casillas, se esperaban %d", path, y, len(row), width)
		}
		for x, terrainID := range row {
			terrain, exists := terrains[terrainID]
			if !exists {
				return nil, fmt.Errorf("mapa %s: terreno desconocido %q en (%d,%d)", path, terrainID, x, y)
			}
			grid[y][x].Terrain = terrain
		}
		if len(definition.Resources) != 0 {
			resourceRow := definition.Resources[y]
			if len(resourceRow) != width {
				return nil, fmt.Errorf("mapa %s: fila %d de recursos tiene %d casillas, se esperaban %d", path, y, len(resourceRow), width)
			}
			for x, resource := range resourceRow {
				if resource == nil {
					continue
				}
				if strings.TrimSpace(resource.Type) == "" || resource.Amount <= 0 {
					return nil, fmt.Errorf("mapa %s: recurso no válido en (%d,%d)", path, x, y)
				}
				grid[y][x].Resource = resource
			}
		}
	}
	return grid, nil
}
