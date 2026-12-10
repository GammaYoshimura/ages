package protocoltest

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"edades/server/internal/match"
)

func TestEjemplosProtocolo(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "docs", "protocolo.md"))
	if err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(strings.NewReader(string(content)))
	insideJSON := false
	var example strings.Builder
	examples := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !insideJSON && line == "```json" {
			insideJSON = true
			example.Reset()
			continue
		}
		if insideJSON && line == "```" {
			envelope, err := match.DecodeEnvelope([]byte(example.String()))
			if err != nil {
				t.Fatalf("ejemplo %d no cumple el sobre v0: %v", examples+1, err)
			}
			if envelope.Type == "" {
				t.Fatalf("ejemplo %d no tiene tipo", examples+1)
			}
			examples++
			insideJSON = false
			continue
		}
		if insideJSON {
			example.WriteString(scanner.Text())
			example.WriteByte('\n')
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if insideJSON {
		t.Fatal("quedó un bloque JSON sin cerrar en docs/protocolo.md")
	}
	if examples == 0 {
		t.Fatal("no se encontraron ejemplos JSON en docs/protocolo.md")
	}
}
