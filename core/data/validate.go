package data

import (
	"bytes"
	"fmt"
	"io/fs"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func validateCatalog(dir fs.FS, name string, encoded []byte) (any, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(encoded))
	if err != nil {
		return nil, fmt.Errorf("leer JSON de %s.json: %w", name, err)
	}
	path := "schemas/" + name + ".schema.json"
	file, err := fs.ReadFile(dir, path)
	if err != nil {
		return nil, fmt.Errorf("leer %s: %w", path, err)
	}
	schemaDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(file))
	if err != nil {
		return nil, fmt.Errorf("leer JSON de %s: %w", path, err)
	}

	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(jsonschema.SchemeURLLoader{})
	schemaURL := "https://edades.invalid/" + path
	if err := compiler.AddResource(schemaURL, schemaDoc); err != nil {
		return nil, fmt.Errorf("registrar %s: %w", path, err)
	}
	schema, err := compiler.Compile(schemaURL)
	if err != nil {
		return nil, fmt.Errorf("compilar %s: %w", path, err)
	}
	if err := schema.Validate(doc); err != nil {
		return nil, fmt.Errorf("validar %s.json: %w", name, err)
	}
	return doc, nil
}
