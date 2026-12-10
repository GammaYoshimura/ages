package match

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"edades/core/events"
	"edades/core/model"
	"github.com/coder/websocket"
)

type JoinRequest struct {
	MatchID string `json:"partidaId"`
	Token   string `json:"token"`
}

type MatchJoiner func(matchID, token string) (*Room, model.PlayerID, error)

// LobbyWebSocketHandler accepts the documented unirse envelope before serving match messages.
func LobbyWebSocketHandler(join MatchJoiner, loop *CommandLoop, registry *Registry, limits ConnectionLimits) (http.Handler, error) {
	if join == nil || loop == nil || registry == nil {
		return nil, fmt.Errorf("unión, cola y registro son obligatorios")
	}
	if err := limits.Validate(); err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			return
		}
		defer func() { _ = connection.CloseNow() }()
		connection.SetReadLimit(limits.MaxMessageBytes)
		messageType, payload, err := connection.Read(request.Context())
		if err != nil || messageType != websocket.MessageText {
			_ = connection.Close(websocket.StatusPolicyViolation, "se esperaba unirse")
			return
		}
		envelope, err := DecodeEnvelope(payload)
		var message JoinRequest
		if err != nil || envelope.Type != "unirse" || json.Unmarshal(envelope.Body, &message) != nil {
			_ = connection.Close(websocket.StatusPolicyViolation, "se esperaba unirse válido")
			return
		}
		room, playerID, err := join(message.MatchID, message.Token)
		if err != nil {
			_ = connection.Close(websocket.StatusPolicyViolation, "no se pudo unir a la partida")
			return
		}
		if err := serveJoinedConnection(request.Context(), connection, room, loop, playerID, registry, limits); err != nil {
			_ = connection.Close(websocket.StatusInternalError, "error de la partida")
		}
	}), nil
}

func serveJoinedConnection(ctx context.Context, connection *websocket.Conn, room *Room, loop *CommandLoop, playerID model.PlayerID, registry *Registry, limits ConnectionLimits) error {
	var writeMu sync.Mutex
	write := func(ctx context.Context, payload []byte) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		return connection.Write(ctx, websocket.MessageText, payload)
	}
	unsubscribe := room.SubscribeEvents(write)
	defer unsubscribe()
	initial, err := room.CompleteStateMessage(playerID)
	if err != nil {
		return err
	}
	if err := write(ctx, initial); err != nil {
		return err
	}
	queryLimiter, err := NewQueryRateLimiter(limits.MaxQueriesPerSecond)
	if err != nil {
		return err
	}
	connection.SetReadLimit(limits.MaxMessageBytes)
	windowStart, messages := time.Now(), 0
	for {
		messageType, payload, err := connection.Read(ctx)
		if err != nil {
			return nil
		}
		now := time.Now()
		if now.Sub(windowStart) >= time.Second {
			windowStart, messages = now, 0
		}
		messages++
		if messages > limits.MaxMessagesPerSecond {
			return fmt.Errorf("límite de mensajes por segundo excedido")
		}
		if messageType != websocket.MessageText {
			continue
		}
		envelope, err := DecodeEnvelope(payload)
		if err != nil {
			continue
		}
		if envelope.Type == "ping" {
			if err := answerPing(ctx, connection, payload, write); err != nil {
				return err
			}
			continue
		}
		if envelope.Type == "resincronizar" {
			var request ResyncRequest
			if json.Unmarshal(envelope.Body, &request) == nil {
				message, needed, err := room.ResyncMessage(request, playerID)
				if err == nil && needed {
					if err := write(ctx, message); err != nil {
						return err
					}
				}
			}
			continue
		}
		if envelope.Type == "consulta" {
			var query QueryMessage
			_ = json.Unmarshal(envelope.Body, &query)
			if !queryLimiter.Allow(now) {
				message, err := QueryErrorEnvelope(query.QueryID, QueryRateLimitCode, "límite de consultas por segundo excedido")
				if err != nil {
					return err
				}
				if err := write(ctx, message); err != nil {
					return err
				}
				continue
			}
			body, err := registry.Dispatch(withPlayerID(ctx, playerID), room, envelope)
			if err == nil {
				message, marshalErr := json.Marshal(Envelope{Version: ProtocolVersion, Type: "respuesta_consulta", Body: body})
				if marshalErr == nil {
					if err := write(ctx, message); err != nil {
						return err
					}
				}
			}
			continue
		}
		if envelope.Type != "comando" {
			continue
		}
		playerContext := withPlayerID(ctx, playerID)
		_, err = loop.Submit(playerContext, func(context.Context) error {
			encodedEvents, dispatchErr := registry.Dispatch(playerContext, room, envelope)
			if dispatchErr != nil {
				return dispatchErr
			}
			var emitted []events.Event
			if err := json.Unmarshal(encodedEvents, &emitted); err != nil {
				return err
			}
			return room.BroadcastEvents(ctx, emitted)
		})
		if err == nil {
			continue
		}
		var command CommandMessage
		_ = json.Unmarshal(envelope.Body, &command)
		message, encodeErr := CommandErrorEnvelope(command.CommandID, err)
		if encodeErr == nil {
			if err := write(ctx, message); err != nil {
				return err
			}
		}
	}
}
