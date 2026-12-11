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
	Version           *int                 `json:"version,omitempty"`
	Metadata          *MapMetadata         `json:"metadatos,omitempty"`
	InitialPlacements []InitialPlacement   `json:"colocacionesIniciales,omitempty"`
	Terrains          [][]*string          `json:"terrenos"`
	Resources         *[][]*model.Resource `json:"recursos,omitempty"`
}

type MapMetadata struct {
	ID          string `json:"id"`
	Type        string `json:"tipo"`
	Name        string `json:"nombre"`
	Description string `json:"descripcion,omitempty"`
}

type InitialPlacement struct {
	PlayerID  model.PlayerID `json:"jugador"`
	Kind      string         `json:"tipo"`
	CatalogID string         `json:"idCatalogo"`
	Position  model.Pos      `json:"posicion"`
}

type MapDocument struct {
	Version           int
	Metadata          *MapMetadata
	Grid              Grid
	InitialPlacements []InitialPlacement
}

// LoadMap carga un mapa rectangular y resuelve sus terrenos con el catálogo indicado.
func LoadMap(dir fs.FS, path string, terrains map[string]model.Terrain) (Grid, error) {
	document, err := LoadMapDocument(dir, path, terrains)
	if err != nil {
		return nil, err
	}
	for y, row := range document.Grid {
		for x, tile := range row {
			if tile.Terrain.Type == "" {
				return nil, fmt.Errorf("mapa %s: falta pintar terreno en (%d,%d)", path, x, y)
			}
		}
	}
	return document.Grid, nil
}

// LoadMapDocument carga mapas v1 y conserva el soporte del formato legado sin versión.
func LoadMapDocument(dir fs.FS, path string, terrains map[string]model.Terrain) (MapDocument, error) {
	encoded, err := fs.ReadFile(dir, path)
	if err != nil {
		return MapDocument{}, fmt.Errorf("leer mapa %s: %w", path, err)
	}
	var definition mapDefinition
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&definition); err != nil {
		return MapDocument{}, fmt.Errorf("leer JSON del mapa %s: %w", path, err)
	}
	version := 0
	if definition.Version != nil {
		version = *definition.Version
		if version != 1 {
			return MapDocument{}, fmt.Errorf("mapa %s: versión no compatible %d", path, version)
		}
		if definition.Metadata == nil {
			return MapDocument{}, fmt.Errorf("mapa %s: falta metadatos en formato v1", path)
		}
		if err := validateMapMetadata(*definition.Metadata); err != nil {
			return MapDocument{}, fmt.Errorf("mapa %s: metadatos no válidos: %w", path, err)
		}
	} else if definition.Metadata != nil || len(definition.InitialPlacements) != 0 {
		return MapDocument{}, fmt.Errorf("mapa %s: metadatos y colocaciones requieren version", path)
	}
	if len(definition.Terrains) == 0 || len(definition.Terrains[0]) == 0 {
		return MapDocument{}, fmt.Errorf("el mapa %s no contiene casillas", path)
	}
	width := len(definition.Terrains[0])
	if definition.Resources != nil && len(*definition.Resources) != len(definition.Terrains) {
		return MapDocument{}, fmt.Errorf("mapa %s: recursos tiene %d filas, se esperaban %d", path, len(*definition.Resources), len(definition.Terrains))
	}
	grid, err := NewGrid(width, len(definition.Terrains))
	if err != nil {
		return MapDocument{}, err
	}
	for y, row := range definition.Terrains {
		if len(row) != width {
			return MapDocument{}, fmt.Errorf("mapa %s: fila %d tiene %d casillas, se esperaban %d", path, y, len(row), width)
		}
		for x, terrainID := range row {
			if terrainID == nil {
				continue
			}
			if strings.TrimSpace(*terrainID) == "" {
				return MapDocument{}, fmt.Errorf("mapa %s: ID de terreno vacío en (%d,%d); usa null para una casilla sin pintar", path, x, y)
			}
			terrain, exists := terrains[*terrainID]
			if !exists {
				return MapDocument{}, fmt.Errorf("mapa %s: terreno desconocido %q en (%d,%d)", path, *terrainID, x, y)
			}
			grid[y][x].Terrain = terrain
		}
		if definition.Resources != nil {
			resourceRow := (*definition.Resources)[y]
			if len(resourceRow) != width {
				return MapDocument{}, fmt.Errorf("mapa %s: fila %d de recursos tiene %d casillas, se esperaban %d", path, y, len(resourceRow), width)
			}
			for x, resource := range resourceRow {
				if resource == nil {
					continue
				}
				if strings.TrimSpace(resource.Type) == "" || resource.Amount <= 0 {
					return MapDocument{}, fmt.Errorf("mapa %s: recurso no válido en (%d,%d)", path, x, y)
				}
				grid[y][x].Resource = resource
			}
		}
	}
	for index, placement := range definition.InitialPlacements {
		if placement.PlayerID <= 0 || (placement.Kind != "unidad" && placement.Kind != "edificio") || strings.TrimSpace(placement.CatalogID) == "" {
			return MapDocument{}, fmt.Errorf("mapa %s: colocación inicial %d no válida", path, index)
		}
		if !grid.InBounds(placement.Position) {
			return MapDocument{}, fmt.Errorf("mapa %s: colocación inicial %d fuera del mapa en %v", path, index, placement.Position)
		}
	}
	return MapDocument{Version: version, Metadata: definition.Metadata, Grid: grid, InitialPlacements: definition.InitialPlacements}, nil
}

func validateMapMetadata(metadata MapMetadata) error {
	if strings.TrimSpace(metadata.ID) == "" || strings.TrimSpace(metadata.Name) == "" {
		return fmt.Errorf("id y nombre son obligatorios")
	}
	if metadata.Type != "partida" && metadata.Type != "historia" {
		return fmt.Errorf("tipo debe ser partida o historia")
	}
	return nil
}
