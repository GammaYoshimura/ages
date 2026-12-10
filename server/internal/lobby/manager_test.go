package lobby_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"edades/server/internal/lobby"
	"edades/server/internal/match"
	"github.com/coder/websocket"
)

func TestTwoPlayersJoinAndMoveInSameDemoMatch(t *testing.T) {
	manager, err := lobby.NewManager()
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	mux := http.NewServeMux()
	manager.Register(mux)
	server := httptest.NewServer(mux)
	defer server.Close()

	response, err := server.Client().Post(server.URL+"/api/partidas", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	var created lobby.CreatedMatch
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("crear partida devolvió %d", response.StatusCode)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dial := func(token string) *websocket.Conn {
		t.Helper()
		connection, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/ws", nil)
		if err != nil {
			t.Fatal(err)
		}
		join, _ := json.Marshal(match.Envelope{Version: match.ProtocolVersion, Type: "unirse", Body: marshal(map[string]string{"partidaId": created.MatchID, "token": token})})
		if err := connection.Write(ctx, websocket.MessageText, join); err != nil {
			t.Fatal(err)
		}
		return connection
	}
	one, two := dial(created.PlayerToken), dial(created.InviteToken)
	defer func() { _ = one.Close(websocket.StatusNormalClosure, "") }()
	defer func() { _ = two.Close(websocket.StatusNormalClosure, "") }()
	read := func(connection *websocket.Conn) match.Envelope {
		t.Helper()
		_, payload, err := connection.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		envelope, err := match.DecodeEnvelope(payload)
		if err != nil {
			t.Fatal(err)
		}
		return envelope
	}
	if got := read(one).Type; got != "estado_completo" {
		t.Fatalf("primer mensaje del anfitrión = %q", got)
	}
	if got := read(two).Type; got != "estado_completo" {
		t.Fatalf("primer mensaje del invitado = %q", got)
	}
	command := `{"v":0,"tipo":"comando","cuerpo":{"idComando":"c-1","seq":1,"comando":"MOVER","idUnidad":1,"destino":{"x":1,"y":0}}}`
	if err := one.Write(ctx, websocket.MessageText, []byte(command)); err != nil {
		t.Fatal(err)
	}
	if got := read(two).Type; got != "eventos" {
		t.Fatalf("mensaje del rival tras MOVER = %q", got)
	}
}

func marshal(value any) json.RawMessage {
	encoded, _ := json.Marshal(value)
	return encoded
}
