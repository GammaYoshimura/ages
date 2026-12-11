package data

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"

	"edades/core/model"
	"edades/core/world"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// ValidateMaps validates editable maps against their schema and loaded catalog IDs.
func ValidateMaps(dir fs.FS, definitions Definitions) (int, error) {
	paths, err := fs.Glob(dir, "mapas/*.json")
	if err != nil {
		return 0, fmt.Errorf("buscar mapas: %w", err)
	}
	schemaBytes, err := fs.ReadFile(dir, "schemas/mapa.schema.json")
	if err != nil {
		return 0, fmt.Errorf("leer schemas/mapa.schema.json: %w", err)
	}
	schemaDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaBytes))
	if err != nil {
		return 0, fmt.Errorf("leer esquema de mapas: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(jsonschema.SchemeURLLoader{})
	const schemaURL = "https://edades.invalid/schemas/mapa.schema.json"
	if err := compiler.AddResource(schemaURL, schemaDoc); err != nil {
		return 0, fmt.Errorf("registrar esquema de mapas: %w", err)
	}
	schema, err := compiler.Compile(schemaURL)
	if err != nil {
		return 0, fmt.Errorf("compilar esquema de mapas: %w", err)
	}
	mapsFS, err := fs.Sub(dir, "mapas")
	if err != nil && len(paths) > 0 {
		return 0, fmt.Errorf("abrir directorio mapas: %w", err)
	}
	terrainCatalog := make(map[string]model.Terrain, len(definitions.Terrains))
	for _, terrain := range definitions.Terrains {
		terrainCatalog[terrain.ID] = model.Terrain{Type: terrain.ID}
	}
	resourceIDs := make(map[string]struct{}, len(definitions.Resources))
	for _, resource := range definitions.Resources {
		resourceIDs[resource.ID] = struct{}{}
	}
	unitIDs := make(map[string]struct{}, len(definitions.Units))
	for _, unit := range definitions.Units {
		unitIDs[unit.ID] = struct{}{}
	}
	buildingIDs := make(map[string]struct{}, len(definitions.Buildings))
	for _, building := range definitions.Buildings {
		buildingIDs[building.ID] = struct{}{}
	}
	for _, filePath := range paths {
		encoded, err := fs.ReadFile(dir, filePath)
		if err != nil {
			return 0, fmt.Errorf("leer %s: %w", filePath, err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(encoded))
		if err != nil {
			return 0, fmt.Errorf("%s: JSON no válido: %w", filePath, err)
		}
		if err := schema.Validate(doc); err != nil {
			return 0, fmt.Errorf("%s: no cumple el esquema: %w", filePath, err)
		}
		mapDocument, err := world.LoadMapDocument(mapsFS, path.Base(filePath), terrainCatalog)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", filePath, err)
		}
		for y, row := range mapDocument.Grid {
			for x, tile := range row {
				if tile.Resource == nil {
					continue
				}
				if _, exists := resourceIDs[tile.Resource.Type]; !exists {
					return 0, fmt.Errorf("%s: recurso desconocido %q en (%d,%d)", filePath, tile.Resource.Type, x, y)
				}
			}
		}
		for index, placement := range mapDocument.InitialPlacements {
			catalog := unitIDs
			if placement.Kind == "edificio" {
				catalog = buildingIDs
			}
			if _, exists := catalog[placement.CatalogID]; !exists {
				return 0, fmt.Errorf("%s: ID de catálogo desconocido %q en colocación %d (%d,%d)", filePath, placement.CatalogID, index, placement.Position.X, placement.Position.Y)
			}
		}
	}
	return len(paths), nil
}
