package match_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"edades/server/internal/match"
	"github.com/coder/websocket"
)

func TestWSConexion(t *testing.T) {
	server := httptest.NewServer(match.WebSocketHandler())
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	address := "ws" + strings.TrimPrefix(server.URL, "http")
	connection, _, err := websocket.Dial(ctx, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = connection.CloseNow() }()
	_, _, err = connection.Read(ctx)
	if websocket.CloseStatus(err) != websocket.StatusNormalClosure {
		t.Fatalf("cierre websocket = %v, estado %v; se esperaba cierre normal", err, websocket.CloseStatus(err))
	}
}
