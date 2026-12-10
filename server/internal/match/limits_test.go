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

func TestLimites(t *testing.T) {
	t.Run("tamaño", func(t *testing.T) {
		connection := limitedTestConnection(t, match.ConnectionLimits{MaxMessageBytes: 4, MaxMessagesPerSecond: 10, MaxQueriesPerSecond: 5})
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := connection.Write(ctx, websocket.MessageText, []byte("demasiado")); err != nil {
			t.Fatal(err)
		}
		if _, _, err := connection.Read(ctx); websocket.CloseStatus(err) != websocket.StatusMessageTooBig {
			t.Fatalf("cierre por tamaño = %v, estado %v", err, websocket.CloseStatus(err))
		}
	})

	t.Run("frecuencia", func(t *testing.T) {
		connection := limitedTestConnection(t, match.ConnectionLimits{MaxMessageBytes: 64, MaxMessagesPerSecond: 1, MaxQueriesPerSecond: 5})
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		for range 2 {
			if err := connection.Write(ctx, websocket.MessageText, []byte("ping")); err != nil {
				break
			}
		}
		if _, _, err := connection.Read(ctx); websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
			t.Fatalf("cierre por frecuencia = %v, estado %v", err, websocket.CloseStatus(err))
		}
	})

	if _, err := match.WebSocketHandlerWithLimits(match.ConnectionLimits{}); err == nil {
		t.Fatal("se aceptaron límites sin configurar")
	}
}

func limitedTestConnection(t *testing.T, limits match.ConnectionLimits) *websocket.Conn {
	t.Helper()
	handler, err := match.WebSocketHandlerWithLimits(limits)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	t.Cleanup(cancel)
	address := "ws" + strings.TrimPrefix(server.URL, "http")
	connection, _, err := websocket.Dial(ctx, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.CloseNow() })
	return connection
}
