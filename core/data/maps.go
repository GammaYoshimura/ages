package data

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"testing/fstest"

	"edades/core/model"
	"edades/core/world"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// ValidateMapDocument validates one versioned map without requiring other map files to be valid.
func ValidateMapDocument(dir fs.FS, filename string, encoded []byte, definitions Definitions) error {
	schema, err := compileMapSchema(dir)
	if err != nil {
		return err
	}
	return validateMapDocument(schema, filename, encoded, definitions)
}

func compileMapSchema(dir fs.FS) (*jsonschema.Schema, error) {
	schemaBytes, err := fs.ReadFile(dir, "schemas/mapa.schema.json")
	if err != nil {
		return nil, fmt.Errorf("leer schemas/mapa.schema.json: %w", err)
	}
	schemaDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaBytes))
	if err != nil {
		return nil, fmt.Errorf("leer esquema de mapas: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(jsonschema.SchemeURLLoader{})
	const schemaURL = "https://edades.invalid/schemas/mapa.schema.json"
	if err := compiler.AddResource(schemaURL, schemaDoc); err != nil {
		return nil, fmt.Errorf("registrar esquema de mapas: %w", err)
	}
	schema, err := compiler.Compile(schemaURL)
	if err != nil {
		return nil, fmt.Errorf("compilar esquema de mapas: %w", err)
	}
	return schema, nil
}

func validateMapDocument(schema *jsonschema.Schema, filename string, encoded []byte, definitions Definitions) error {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(encoded))
	if err != nil {
		return fmt.Errorf("%s: JSON no válido: %w", filename, err)
	}
	if err := schema.Validate(doc); err != nil {
		return fmt.Errorf("%s: no cumple el esquema: %w", filename, err)
	}
	mapsFS := fstest.MapFS{path.Base(filename): &fstest.MapFile{Data: encoded}}
	terrainCatalog := make(map[string]model.Terrain, len(definitions.Terrains))
	for _, terrain := range definitions.Terrains {
		terrainCatalog[terrain.ID] = model.Terrain{Type: terrain.ID}
	}
	mapDocument, err := world.LoadMapDocument(mapsFS, path.Base(filename), terrainCatalog)
	if err != nil {
		return fmt.Errorf("%s: %w", filename, err)
	}
	resourceIDs := make(map[string]struct{}, len(definitions.Resources))
	for _, resource := range definitions.Resources {
		resourceIDs[resource.ID] = struct{}{}
	}
	for y, row := range mapDocument.Grid {
		for x, tile := range row {
			if tile.Resource == nil {
				continue
			}
			if _, exists := resourceIDs[tile.Resource.Type]; !exists {
				return fmt.Errorf("%s: recurso desconocido %q en (%d,%d)", filename, tile.Resource.Type, x, y)
			}
		}
	}
	unitIDs := make(map[string]struct{}, len(definitions.Units))
	for _, unit := range definitions.Units {
		unitIDs[unit.ID] = struct{}{}
	}
	buildingIDs := make(map[string]struct{}, len(definitions.Buildings))
	for _, building := range definitions.Buildings {
		buildingIDs[building.ID] = struct{}{}
	}
	for index, placement := range mapDocument.InitialPlacements {
		catalog := unitIDs
		if placement.Kind == "edificio" {
			catalog = buildingIDs
		}
		if _, exists := catalog[placement.CatalogID]; !exists {
			return fmt.Errorf("%s: ID de catálogo desconocido %q en colocación %d (%d,%d)", filename, placement.CatalogID, index, placement.Position.X, placement.Position.Y)
		}
	}
	return nil
}

// ValidateMaps validates editable maps against their schema and loaded catalog IDs.
func ValidateMaps(dir fs.FS, definitions Definitions) (int, error) {
	paths, err := fs.Glob(dir, "mapas/*.json")
	if err != nil {
		return 0, fmt.Errorf("buscar mapas: %w", err)
	}
	schema, err := compileMapSchema(dir)
	if err != nil {
		return 0, err
	}
	for _, filePath := range paths {
		encoded, err := fs.ReadFile(dir, filePath)
		if err != nil {
			return 0, fmt.Errorf("leer %s: %w", filePath, err)
		}
		if err := validateMapDocument(schema, filePath, encoded, definitions); err != nil {
			return 0, err
		}
	}
	return len(paths), nil
}
