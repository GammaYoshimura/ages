package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

const maxMapFileBytes = 2 << 20

var mapIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

type mapStore struct {
	root string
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
	mux.HandleFunc("GET /api/mapas", store.list)
	mux.HandleFunc("GET /api/mapas/{id}", store.get)
	mux.HandleFunc("PUT /api/mapas/{id}", store.put)
	return mux, nil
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

func (store *mapStore) put(response http.ResponseWriter, request *http.Request) {
	id := request.PathValue("id")
	path, ok := store.filePath(id)
	if !ok {
		http.NotFound(response, request)
		return
	}
	request.Body = http.MaxBytesReader(response, request.Body, maxMapFileBytes)
	encoded, err := io.ReadAll(request.Body)
	if err != nil {
		http.Error(response, "no se pudo leer el mapa o supera el límite permitido", http.StatusBadRequest)
		return
	}
	var mapDocument struct {
		Version  int `json:"version"`
		Metadata struct {
			ID string `json:"id"`
		} `json:"metadatos"`
	}
	if !json.Valid(encoded) || json.Unmarshal(encoded, &mapDocument) != nil || mapDocument.Version != 1 || mapDocument.Metadata.ID != id {
		http.Error(response, "el JSON del mapa debe ser v1 y su ID debe coincidir con la ruta", http.StatusBadRequest)
		return
	}
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		http.Error(response, "el destino no es un archivo regular", http.StatusBadRequest)
		return
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		http.Error(response, "no se pudo acceder al destino", http.StatusInternalServerError)
		return
	}
	file, err := os.CreateTemp(store.root, ".mapa-*.tmp")
	if err != nil {
		http.Error(response, "no se pudo preparar el guardado", http.StatusInternalServerError)
		return
	}
	temporaryPath := file.Name()
	defer func() { _ = os.Remove(temporaryPath) }()
	if err := file.Chmod(0o644); err != nil {
		_ = file.Close()
		http.Error(response, "no se pudo preparar el archivo", http.StatusInternalServerError)
		return
	}
	if _, err := file.Write(encoded); err != nil {
		_ = file.Close()
		http.Error(response, "no se pudo escribir el mapa", http.StatusInternalServerError)
		return
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		http.Error(response, "no se pudo guardar el mapa", http.StatusInternalServerError)
		return
	}
	if err := file.Close(); err != nil {
		http.Error(response, "no se pudo cerrar el archivo", http.StatusInternalServerError)
		return
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		http.Error(response, "no se pudo finalizar el guardado", http.StatusInternalServerError)
		return
	}
	response.WriteHeader(http.StatusNoContent)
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
