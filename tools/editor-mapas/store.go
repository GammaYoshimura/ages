package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	gamedata "edades/core/data"
)

const maxMapFileBytes = 2 << 20

var mapIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

//go:embed ui/*
var editorAssets embed.FS

type mapStore struct {
	root string
	mu   sync.Mutex
}

func newMapHandler(directory string) (http.Handler, error) {
	if directory == "" {
		return nil, fmt.Errorf("falta el directorio de mapas")
	}
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return nil, fmt.Errorf("resolver el directorio de mapas: %w", err)
	}
	if err := os.MkdirAll(absolute, 0o755); err != nil {
		return nil, fmt.Errorf("crear el directorio de mapas: %w", err)
	}
	root, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return nil, fmt.Errorf("resolver el directorio de mapas: %w", err)
	}
	store := &mapStore{root: root}
	mux := http.NewServeMux()
	uiFiles, err := fs.Sub(editorAssets, "ui")
	if err != nil {
		return nil, fmt.Errorf("abrir interfaz del editor: %w", err)
	}
	mux.HandleFunc("GET /{$}", func(response http.ResponseWriter, _ *http.Request) {
		encoded, err := editorAssets.ReadFile("ui/index.html")
		if err != nil {
			http.Error(response, "no se pudo leer el editor", http.StatusInternalServerError)
			return
		}
		response.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = response.Write(encoded)
	})
	mux.Handle("GET /ui/", http.StripPrefix("/ui/", http.FileServer(http.FS(uiFiles))))
	mux.HandleFunc("GET /api/terrenos", store.terrainCatalog)
	mux.HandleFunc("GET /api/catalogos/{tipo}", store.catalog)
	mux.HandleFunc("GET /api/mapas", store.list)
	mux.HandleFunc("POST /api/mapas", store.create)
	mux.HandleFunc("GET /api/mapas/{id}/exportar", store.export)
	mux.HandleFunc("GET /api/mapas/{id}", store.get)
	mux.HandleFunc("PUT /api/mapas/{id}", store.put)
	mux.HandleFunc("POST /api/mapas/{id}/renombrar", store.rename)
	return mux, nil
}

func (store *mapStore) catalog(response http.ResponseWriter, request *http.Request) {
	fieldByType := map[string]string{
		"unidades":  "unidades",
		"edificios": "edificios",
		"recursos":  "recursos",
	}
	field, ok := fieldByType[request.PathValue("tipo")]
	if !ok {
		http.NotFound(response, request)
		return
	}
	path := filepath.Join(filepath.Dir(store.root), field+".json")
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(response, request)
		return
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxMapFileBytes {
		http.Error(response, "el catálogo no es un archivo regular", http.StatusBadRequest)
		return
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		http.Error(response, "no se pudo leer el catálogo", http.StatusInternalServerError)
		return
	}
	var envelope struct {
		Complete bool            `json:"completo"`
		Items    json.RawMessage `json:"-"`
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &document); err != nil {
		http.Error(response, "el catálogo contiene JSON no válido", http.StatusBadRequest)
		return
	}
	if err := json.Unmarshal(document["completo"], &envelope.Complete); err != nil || json.Unmarshal(document[field], &envelope.Items) != nil {
		http.Error(response, "el catálogo no tiene el formato esperado", http.StatusBadRequest)
		return
	}
	var rawItems []json.RawMessage
	if err := json.Unmarshal(envelope.Items, &rawItems); err != nil {
		http.Error(response, "la lista del catálogo no es válida", http.StatusBadRequest)
		return
	}
	type footprintCell struct {
		X int `json:"x"`
		Y int `json:"y"`
	}
	items := make([]struct {
		ID        string          `json:"id"`
		Footprint []footprintCell `json:"huella,omitempty"`
	}, 0, len(rawItems))
	for _, raw := range rawItems {
		var item struct {
			ID        string          `json:"id"`
			Footprint []footprintCell `json:"huella"`
		}
		if err := json.Unmarshal(raw, &item); err != nil || strings.TrimSpace(item.ID) == "" {
			continue
		}
		items = append(items, struct {
			ID        string          `json:"id"`
			Footprint []footprintCell `json:"huella,omitempty"`
		}{ID: item.ID, Footprint: item.Footprint})
	}
	writeJSON(response, http.StatusOK, struct {
		Complete bool `json:"completo"`
		Items    any  `json:"items"`
	}{Complete: envelope.Complete, Items: items})
}

func (store *mapStore) terrainCatalog(response http.ResponseWriter, request *http.Request) {
	path := filepath.Join(filepath.Dir(store.root), "terrenos.json")
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(response, request)
		return
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxMapFileBytes {
		http.Error(response, "el catálogo de terrenos no es un archivo regular", http.StatusBadRequest)
		return
	}
	encoded, err := os.ReadFile(path)
	if err != nil || len(encoded) > maxMapFileBytes {
		http.Error(response, "no se pudo leer el catálogo de terrenos", http.StatusInternalServerError)
		return
	}
	var catalog struct {
		Complete bool `json:"completo"`
		Terrains []struct {
			ID string `json:"id"`
		} `json:"terrenos"`
	}
	if err := json.Unmarshal(encoded, &catalog); err != nil {
		http.Error(response, "el catálogo de terrenos contiene JSON no válido", http.StatusBadRequest)
		return
	}
	ids := make([]string, 0, len(catalog.Terrains))
	for _, terrain := range catalog.Terrains {
		if strings.TrimSpace(terrain.ID) != "" {
			ids = append(ids, terrain.ID)
		}
	}
	writeJSON(response, http.StatusOK, struct {
		Complete bool     `json:"completo"`
		IDs      []string `json:"ids"`
	}{Complete: catalog.Complete, IDs: ids})
}

func (store *mapStore) list(response http.ResponseWriter, _ *http.Request) {
	entries, err := os.ReadDir(store.root)
	if err != nil {
		http.Error(response, "no se pudo leer la biblioteca de mapas", http.StatusInternalServerError)
		return
	}
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		id := entry.Name()[:len(entry.Name())-len(filepath.Ext(entry.Name()))]
		if mapIDPattern.MatchString(id) {
			ids = append(ids, id)
		}
	}
	writeJSON(response, http.StatusOK, ids)
}

func (store *mapStore) get(response http.ResponseWriter, request *http.Request) {
	path, ok := store.filePath(request.PathValue("id"))
	if !ok {
		http.NotFound(response, request)
		return
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(response, request)
		return
	}
	if err != nil || !info.Mode().IsRegular() {
		http.Error(response, "el archivo de mapa no es válido", http.StatusBadRequest)
		return
	}
	file, err := os.Open(path)
	if err != nil {
		http.Error(response, "no se pudo leer el mapa", http.StatusInternalServerError)
		return
	}
	defer func() { _ = file.Close() }()
	encoded, err := io.ReadAll(io.LimitReader(file, maxMapFileBytes+1))
	if err != nil || len(encoded) > maxMapFileBytes {
		http.Error(response, "el archivo de mapa supera el límite permitido", http.StatusBadRequest)
		return
	}
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = response.Write(encoded)
}

func (store *mapStore) create(response http.ResponseWriter, request *http.Request) {
	encoded, id, err := readSubmittedMap(response, request, "")
	if err != nil {
		return
	}
	if err := store.validateDocument(id, encoded); err != nil {
		http.Error(response, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	path, _ := store.filePath(id)
	store.mu.Lock()
	defer store.mu.Unlock()
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			http.Error(response, "el destino no es un archivo regular", http.StatusBadRequest)
			return
		}
		http.Error(response, "ya existe un mapa con ese ID", http.StatusConflict)
		return
	} else if !errors.Is(err, os.ErrNotExist) {
		http.Error(response, "no se pudo comprobar el ID", http.StatusInternalServerError)
		return
	}
	if err := writeAtomic(store.root, path, encoded); err != nil {
		http.Error(response, "no se pudo crear el mapa", http.StatusInternalServerError)
		return
	}
	response.WriteHeader(http.StatusCreated)
}

func (store *mapStore) put(response http.ResponseWriter, request *http.Request) {
	id := request.PathValue("id")
	path, ok := store.filePath(id)
	if !ok {
		http.NotFound(response, request)
		return
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(response, request)
		return
	}
	if err != nil || !info.Mode().IsRegular() {
		http.Error(response, "el destino no es un archivo regular", http.StatusBadRequest)
		return
	}
	encoded, _, err := readSubmittedMap(response, request, id)
	if err != nil {
		return
	}
	if err := store.validateDocument(id, encoded); err != nil {
		http.Error(response, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if err := writeAtomic(store.root, path, encoded); err != nil {
		http.Error(response, "no se pudo guardar el mapa", http.StatusInternalServerError)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}

func (store *mapStore) rename(response http.ResponseWriter, request *http.Request) {
	store.mu.Lock()
	defer store.mu.Unlock()
	oldID := request.PathValue("id")
	oldPath, ok := store.filePath(oldID)
	if !ok {
		http.NotFound(response, request)
		return
	}
	info, err := os.Lstat(oldPath)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(response, request)
		return
	}
	if err != nil || !info.Mode().IsRegular() {
		http.Error(response, "el mapa de origen no es un archivo regular", http.StatusBadRequest)
		return
	}
	request.Body = http.MaxBytesReader(response, request.Body, 4096)
	var renameRequest struct {
		ID   string `json:"id"`
		Name string `json:"nombre"`
	}
	if err := json.NewDecoder(request.Body).Decode(&renameRequest); err != nil || !mapIDPattern.MatchString(renameRequest.ID) || strings.TrimSpace(renameRequest.Name) == "" {
		http.Error(response, "se requiere un ID y un nombre válidos", http.StatusBadRequest)
		return
	}
	newPath, _ := store.filePath(renameRequest.ID)
	if _, err := os.Lstat(newPath); err == nil {
		http.Error(response, "ya existe un mapa con ese ID", http.StatusConflict)
		return
	} else if !errors.Is(err, os.ErrNotExist) {
		http.Error(response, "no se pudo comprobar el nuevo ID", http.StatusInternalServerError)
		return
	}
	encoded, err := os.ReadFile(oldPath)
	if err != nil || len(encoded) > maxMapFileBytes {
		http.Error(response, "no se pudo leer el mapa de origen", http.StatusInternalServerError)
		return
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &document); err != nil {
		http.Error(response, "el mapa guardado no contiene JSON válido", http.StatusBadRequest)
		return
	}
	var metadata map[string]any
	if err := json.Unmarshal(document["metadatos"], &metadata); err != nil || metadata == nil {
		http.Error(response, "el mapa guardado no tiene metadatos válidos", http.StatusBadRequest)
		return
	}
	metadata["id"], metadata["nombre"] = renameRequest.ID, strings.TrimSpace(renameRequest.Name)
	document["metadatos"], err = json.Marshal(metadata)
	if err != nil {
		http.Error(response, "no se pudieron actualizar los metadatos", http.StatusInternalServerError)
		return
	}
	encoded, err = json.MarshalIndent(document, "", "  ")
	if err != nil {
		http.Error(response, "no se pudo serializar el mapa", http.StatusInternalServerError)
		return
	}
	if err := store.validateDocument(renameRequest.ID, encoded); err != nil {
		http.Error(response, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if err := writeAtomic(store.root, newPath, encoded); err != nil {
		http.Error(response, "no se pudo guardar el mapa renombrado", http.StatusInternalServerError)
		return
	}
	if err := os.Remove(oldPath); err != nil {
		_ = os.Remove(newPath)
		http.Error(response, "no se pudo retirar el nombre anterior", http.StatusInternalServerError)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}

func (store *mapStore) export(response http.ResponseWriter, request *http.Request) {
	id := request.PathValue("id")
	path, ok := store.filePath(id)
	if !ok {
		http.NotFound(response, request)
		return
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(response, request)
		return
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxMapFileBytes {
		http.Error(response, "el archivo de mapa no es válido", http.StatusBadRequest)
		return
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		http.Error(response, "no se pudo leer el mapa", http.StatusInternalServerError)
		return
	}
	if err := store.validateDocument(id, encoded); err != nil {
		http.Error(response, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.Header().Set("Content-Disposition", `attachment; filename="`+id+`.json"`)
	_, _ = response.Write(encoded)
}

func (store *mapStore) validateDocument(id string, encoded []byte) error {
	dataDirectory := os.DirFS(filepath.Dir(store.root))
	definitions, err := gamedata.Load(dataDirectory)
	if err != nil {
		return err
	}
	return gamedata.ValidateMapDocument(dataDirectory, id+".json", encoded, definitions)
}

func readSubmittedMap(response http.ResponseWriter, request *http.Request, expectedID string) ([]byte, string, error) {
	request.Body = http.MaxBytesReader(response, request.Body, maxMapFileBytes)
	encoded, err := io.ReadAll(request.Body)
	if err != nil {
		http.Error(response, "no se pudo leer el mapa o supera el límite permitido", http.StatusBadRequest)
		return nil, "", err
	}
	var mapDocument struct {
		Version  int `json:"version"`
		Metadata struct {
			ID string `json:"id"`
		} `json:"metadatos"`
	}
	if !json.Valid(encoded) || json.Unmarshal(encoded, &mapDocument) != nil || mapDocument.Version != 1 || !mapIDPattern.MatchString(mapDocument.Metadata.ID) {
		http.Error(response, "el JSON del mapa debe ser v1 e incluir un ID válido", http.StatusBadRequest)
		return nil, "", fmt.Errorf("JSON o metadatos no válidos")
	}
	if expectedID != "" && mapDocument.Metadata.ID != expectedID {
		http.Error(response, "el ID de metadatos no coincide con la ruta", http.StatusBadRequest)
		return nil, "", fmt.Errorf("ID de metadatos no coincide")
	}
	return encoded, mapDocument.Metadata.ID, nil
}

func writeAtomic(root, path string, encoded []byte) error {
	file, err := os.CreateTemp(root, ".mapa-*.tmp")
	if err != nil {
		return err
	}
	temporaryPath := file.Name()
	defer func() { _ = os.Remove(temporaryPath) }()
	if err := file.Chmod(0o644); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(encoded); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return err
	}
	return nil
}

func (store *mapStore) filePath(id string) (string, bool) {
	if !mapIDPattern.MatchString(id) {
		return "", false
	}
	return filepath.Join(store.root, id+".json"), true
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
