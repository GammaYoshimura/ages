package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditorSoloGuardaYLeeEnLaBibliotecaDeMapas(t *testing.T) {
	handler, directory, _ := newTestMapHandler(t)
	server := httptest.NewServer(handler)
	defer server.Close()

	list := request(t, server.Client(), http.MethodGet, server.URL+"/api/mapas", "")
	if list.StatusCode != http.StatusOK || readBody(t, list) != "[]\n" {
		t.Fatalf("biblioteca vacía: código %d", list.StatusCode)
	}

	response := request(t, server.Client(), http.MethodPost, server.URL+"/api/mapas", validMapJSON("bosque-prueba"))
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("crear mapa: código %d, cuerpo %q", response.StatusCode, readBody(t, response))
	}
	if _, err := os.Stat(filepath.Join(directory, "bosque-prueba.json")); err != nil {
		t.Fatalf("no se guardó bajo el directorio permitido: %v", err)
	}

	response = request(t, server.Client(), http.MethodGet, server.URL+"/api/mapas/bosque-prueba", "")
	if response.StatusCode != http.StatusOK || !strings.Contains(readBody(t, response), `"id":"bosque-prueba"`) {
		t.Fatalf("leer mapa guardado: código %d", response.StatusCode)
	}
	response = request(t, server.Client(), http.MethodGet, server.URL+"/api/mapas", "")
	if body := readBody(t, response); response.StatusCode != http.StatusOK || body != "[\"bosque-prueba\"]\n" {
		t.Fatalf("biblioteca tras guardar: código %d cuerpo %s", response.StatusCode, body)
	}
	response = request(t, server.Client(), http.MethodPut, server.URL+"/api/mapas/bosque-prueba", strings.Replace(validMapJSON("bosque-prueba"), "Mapa prueba", "Bosque editado", 1))
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("actualizar mapa: código %d, cuerpo %q", response.StatusCode, readBody(t, response))
	}
	response = request(t, server.Client(), http.MethodPost, server.URL+"/api/mapas", validMapJSON("bosque-prueba"))
	_ = readBody(t, response)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("crear con ID existente respondió %d", response.StatusCode)
	}
	response = request(t, server.Client(), http.MethodPost, server.URL+"/api/mapas/bosque-prueba/renombrar", `{"id":"bosque-nuevo","nombre":"Bosque editado"}`)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("renombrar mapa: código %d, cuerpo %q", response.StatusCode, readBody(t, response))
	}
	response = request(t, server.Client(), http.MethodGet, server.URL+"/api/mapas/bosque-nuevo", "")
	body := readBody(t, response)
	if response.StatusCode != http.StatusOK || !strings.Contains(body, `"id": "bosque-nuevo"`) || !strings.Contains(body, `"nombre": "Bosque editado"`) {
		t.Fatalf("metadatos del mapa renombrado: código %d cuerpo %s", response.StatusCode, body)
	}
	if _, err := os.Stat(filepath.Join(directory, "bosque-prueba.json")); !os.IsNotExist(err) {
		t.Fatalf("el archivo con el ID anterior sigue presente: %v", err)
	}
}

func TestEditorRechazaTraversalMetodosYJSONInvalido(t *testing.T) {
	handler, _, dataDirectory := newTestMapHandler(t)
	outside := filepath.Join(dataDirectory, "secreto.json")
	if err := os.WriteFile(outside, []byte("secreto"), 0o600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	for _, id := range []string{"../secreto", "mapa.json", "UPPER", "..%2Fsecreto"} {
		response := request(t, server.Client(), http.MethodGet, server.URL+"/api/mapas/"+id, "")
		_ = readBody(t, response)
		if response.StatusCode == http.StatusOK {
			t.Errorf("ID traversal %q no fue rechazado", id)
		}
	}
	response := request(t, server.Client(), http.MethodPost, server.URL+"/api/mapas/mapa", validMapJSON("mapa"))
	_ = readBody(t, response)
	if response.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST de ruta de mapa respondió %d", response.StatusCode)
	}
	response = request(t, server.Client(), http.MethodPost, server.URL+"/api/mapas", validMapJSON("mapa"))
	_ = readBody(t, response)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("no se pudo preparar mapa de prueba: %d", response.StatusCode)
	}
	response = request(t, server.Client(), http.MethodPut, server.URL+"/api/mapas/mapa", `{}`)
	_ = readBody(t, response)
	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("JSON sin metadatos respondió %d", response.StatusCode)
	}
	if content, err := os.ReadFile(outside); err != nil || string(content) != "secreto" {
		t.Fatalf("un intento de traversal cambió el archivo ajeno: %q, error %v", content, err)
	}
}

func TestEditorSirveLaInterfazLocal(t *testing.T) {
	handler, _, _ := newTestMapHandler(t)
	server := httptest.NewServer(handler)
	defer server.Close()
	for path, contains := range map[string]string{"/": "Mapas y escenarios", "/ui/app.js": "No se guardó; el borrador sigue abierto", "/ui/isometria.mjs": "casillaEnPunto", "/ui/colocaciones.mjs": "validarColocaciones", "/ui/editor.css": "map-canvas-wrap"} {
		response := request(t, server.Client(), http.MethodGet, server.URL+path, "")
		body := readBody(t, response)
		if response.StatusCode != http.StatusOK || !strings.Contains(body, contains) {
			t.Errorf("interfaz %s: código %d, contiene %q", path, response.StatusCode, contains)
		}
	}
}

func TestEditorLeeSoloElCatalogoDeTerrenosDelDirectorioDeDatos(t *testing.T) {
	handler, _, dataDirectory := newTestMapHandler(t)
	if err := os.WriteFile(filepath.Join(dataDirectory, "terrenos.json"), []byte(`{"completo":false,"terrenos":[{"id":"pradera"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	response := request(t, server.Client(), http.MethodGet, server.URL+"/api/terrenos", "")
	body := readBody(t, response)
	if response.StatusCode != http.StatusOK || !strings.Contains(body, `"completo":false`) || !strings.Contains(body, `"pradera"`) {
		t.Fatalf("respuesta del catálogo: código %d cuerpo %s", response.StatusCode, body)
	}
}

func TestEditorDevuelveIDsDeCatalogosSinExponerValoresDelJuego(t *testing.T) {
	handler, _, dataDirectory := newTestMapHandler(t)
	fixtures := map[string]string{
		"unidades.json":  `{"completo":false,"unidades":[{"id":"unidad-prueba","vida":17,"dañoBase":4}]}`,
		"edificios.json": `{"completo":true,"edificios":[{"id":"edificio-prueba","vida":22,"huella":[{"x":0,"y":0},{"x":1,"y":0}]}]}`,
		"recursos.json":  `{"completo":false,"recursos":[]}`,
	}
	for name, content := range fixtures {
		if err := os.WriteFile(filepath.Join(dataDirectory, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	for endpoint, want := range map[string][]string{
		"unidades":  {`"completo":false`, `"unidad-prueba"`},
		"edificios": {`"completo":true`, `"edificio-prueba"`, `"huella"`},
		"recursos":  {`"completo":false`, `"items":[]`},
	} {
		response := request(t, server.Client(), http.MethodGet, server.URL+"/api/catalogos/"+endpoint, "")
		body := readBody(t, response)
		if response.StatusCode != http.StatusOK {
			t.Errorf("catálogo %s respondió %d: %s", endpoint, response.StatusCode, body)
		}
		for _, fragment := range want {
			if !strings.Contains(body, fragment) {
				t.Errorf("catálogo %s no contiene %s: %s", endpoint, fragment, body)
			}
		}
		if strings.Contains(body, `"vida"`) || strings.Contains(body, `"dañoBase"`) {
			t.Errorf("catálogo %s expuso estadísticas que el editor no necesita: %s", endpoint, body)
		}
	}
	response := request(t, server.Client(), http.MethodGet, server.URL+"/api/catalogos/ventajas", "")
	_ = readBody(t, response)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("se expuso catálogo no permitido: %d", response.StatusCode)
	}
}

func TestEditorGuardaYExportaMapasDePartidaYEscenariosValidados(t *testing.T) {
	handler, mapsDirectory, _ := newTestMapHandler(t)
	server := httptest.NewServer(handler)
	defer server.Close()
	for _, kind := range []string{"partida", "historia"} {
		id := "mapa-" + kind
		encoded := strings.Replace(validMapJSON(id), `"tipo":"partida"`, `"tipo":"`+kind+`"`, 1)
		create := request(t, server.Client(), http.MethodPost, server.URL+"/api/mapas", encoded)
		if create.StatusCode != http.StatusCreated {
			t.Fatalf("guardar %s: código %d, cuerpo %q", kind, create.StatusCode, readBody(t, create))
		}
		export := request(t, server.Client(), http.MethodGet, server.URL+"/api/mapas/"+id+"/exportar", "")
		body := readBody(t, export)
		if export.StatusCode != http.StatusOK || body != encoded {
			t.Fatalf("exportar %s: código %d, contenido %s", kind, export.StatusCode, body)
		}
		if filename := export.Header.Get("Content-Disposition"); filename != `attachment; filename="`+id+`.json"` {
			t.Fatalf("nombre del archivo exportado %q", filename)
		}
		if _, err := os.Stat(filepath.Join(mapsDirectory, id+".json")); err != nil {
			t.Fatalf("el archivo exportado no está versionado en data/mapas: %v", err)
		}
	}
	invalid := strings.Replace(validMapJSON("mapa-terreno-desconocido"), `[[null]]`, `[["no-existe-en-catalogo"]]`, 1)
	response := request(t, server.Client(), http.MethodPost, server.URL+"/api/mapas", invalid)
	body := readBody(t, response)
	if response.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, "terreno desconocido") {
		t.Fatalf("se guardó una referencia de catálogo inválida: código %d cuerpo %s", response.StatusCode, body)
	}
	if _, err := os.Stat(filepath.Join(mapsDirectory, "mapa-terreno-desconocido.json")); !os.IsNotExist(err) {
		t.Fatalf("se persistió el mapa inválido: %v", err)
	}
}

func TestEditorSoloEscuchaEnLoopback(t *testing.T) {
	for _, address := range []string{"127.0.0.1:8091", "[::1]:8091", "localhost:8091"} {
		if err := validateLocalAddress(address); err != nil {
			t.Errorf("se rechazó dirección local %q: %v", address, err)
		}
	}
	if err := validateLocalAddress("0.0.0.0:8091"); err == nil {
		t.Fatal("se aceptó una dirección accesible desde la red")
	}
}

func validMapJSON(id string) string {
	return `{"version":1,"metadatos":{"id":"` + id + `","tipo":"partida","nombre":"Mapa prueba"},"terrenos":[[null]]}`
}

func newTestMapHandler(t *testing.T) (http.Handler, string, string) {
	t.Helper()
	dataDirectory := t.TempDir()
	source := filepath.Join("..", "..", "data")
	entries, err := os.ReadDir(source)
	if err != nil {
		t.Fatalf("leer datos del proyecto: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		copyTestFile(t, filepath.Join(source, entry.Name()), filepath.Join(dataDirectory, entry.Name()))
	}
	if err := os.MkdirAll(filepath.Join(dataDirectory, "schemas"), 0o755); err != nil {
		t.Fatal(err)
	}
	schemaDirectory := filepath.Join(source, "schemas")
	schemas, err := os.ReadDir(schemaDirectory)
	if err != nil {
		t.Fatal(err)
	}
	for _, schema := range schemas {
		if schema.IsDir() || filepath.Ext(schema.Name()) != ".json" {
			continue
		}
		copyTestFile(t, filepath.Join(schemaDirectory, schema.Name()), filepath.Join(dataDirectory, "schemas", schema.Name()))
	}
	mapsDirectory := filepath.Join(dataDirectory, "mapas")
	handler, err := newMapHandler(mapsDirectory)
	if err != nil {
		t.Fatal(err)
	}
	return handler, mapsDirectory, dataDirectory
}

func copyTestFile(t *testing.T, source, destination string) {
	t.Helper()
	encoded, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, encoded, 0o600); err != nil {
		t.Fatal(err)
	}
}

func request(t *testing.T, client *http.Client, method, url, body string) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	request, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func readBody(t *testing.T, response *http.Response) string {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}
