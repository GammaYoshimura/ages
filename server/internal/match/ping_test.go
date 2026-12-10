package match_test

import (
	"context"
	"testing"
	"time"

	"edades/server/internal/match"
	"github.com/coder/websocket"
)

func TestPingPong(t *testing.T) {
	connection := limitedTestConnection(t, match.ConnectionLimits{MaxMessageBytes: 1024, MaxMessagesPerSecond: 5, MaxQueriesPerSecond: 5})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := connection.Write(ctx, websocket.MessageText, []byte(`{"v":0,"tipo":"ping","cuerpo":{"marca":"latido-1"}}`)); err != nil {
		t.Fatal(err)
	}
	_, payload, err := connection.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got, err := match.DecodeEnvelope(payload)
	if err != nil {
		t.Fatal(err)
	}
	if got.Type != "pong" || string(got.Body) != `{"marca":"latido-1"}` {
		t.Fatalf("respuesta ping = %+v", got)
	}
}
