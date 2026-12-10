// Package data carga los catálogos que consume la simulación.
package data

import (
	"encoding/json"
	"fmt"
	"io/fs"

	"edades/core/model"
)

type TerrainType struct {
	ID           string   `json:"id"`
	MovementCost *int     `json:"costeMovimiento"`
	Passable     *bool    `json:"transitable"`
	DefenseBonus *float64 `json:"bonusDefensa"`
}

type ResourceType struct {
	ID string `json:"id"`
}

type UnitType struct {
	ID              string `json:"id"`
	Health          *int   `json:"vida"`
	MovementPerTurn *int   `json:"puntosMovimiento"`
	ActionsPerTurn  *int   `json:"accionesPorTurno"`
}

type BuildingType struct {
	ID        string      `json:"id"`
	Health    *int        `json:"vida"`
	Footprint []model.Pos `json:"huella"`
}

type AgeType struct {
	ID string `json:"id"`
}

type TechnologyType struct {
	ID string `json:"id"`
}

type Definitions struct {
	Terrains     []TerrainType
	Resources    []ResourceType
	Units        []UnitType
	Buildings    []BuildingType
	Ages         []AgeType
	Technologies []TechnologyType
	Advantages   map[string]map[string]*float64
	Complete     map[string]bool
	Pending      []string
}

// Load lee y valida los catálogos en modo de desarrollo. Pending enumera los avisos.
func Load(dir fs.FS) (Definitions, error) {
	definitions := Definitions{Complete: make(map[string]bool)}
	catalogs := []struct {
		name    string
		content any
	}{
		{"terrenos", &definitions.Terrains},
		{"recursos", &definitions.Resources},
		{"unidades", &definitions.Units},
		{"edificios", &definitions.Buildings},
		{"edades", &definitions.Ages},
		{"tecnologias", &definitions.Technologies},
		{"ventajas", &definitions.Advantages},
	}
	for _, catalog := range catalogs {
		complete, pending, err := loadCatalog(dir, catalog.name, catalog.content)
		if err != nil {
			return Definitions{}, err
		}
		definitions.Complete[catalog.name] = complete
		definitions.Pending = append(definitions.Pending, pending...)
	}
	return definitions, nil
}

func loadCatalog(dir fs.FS, name string, content any) (bool, []string, error) {
	path := name + ".json"
	encoded, err := fs.ReadFile(dir, path)
	if err != nil {
		return false, nil, fmt.Errorf("leer %s: %w", path, err)
	}
	doc, err := validateCatalog(dir, name, encoded)
	if err != nil {
		return false, nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return false, nil, fmt.Errorf("leer JSON de %s: %w", path, err)
	}
	var complete bool
	if err := json.Unmarshal(fields["completo"], &complete); err != nil {
		return false, nil, fmt.Errorf("%s#/completo: %w", path, err)
	}
	if err := json.Unmarshal(fields[name], content); err != nil {
		return false, nil, fmt.Errorf("%s#/%s: %w", path, name, err)
	}
	var pending []string
	if !complete {
		pending = append(pending, path+"#/completo")
	}
	return complete, appendNullPaths(pending, doc, path+"#"), nil
}
