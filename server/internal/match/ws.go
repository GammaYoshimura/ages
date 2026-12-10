package match

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"edades/core/model"
	"github.com/coder/websocket"
)

func WebSocketHandler() http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			return
		}
		_ = connection.Close(websocket.StatusNormalClosure, "")
	})
}

func CommandWebSocketHandler(room *Room, loop *CommandLoop, playerID model.PlayerID, registry *Registry, limits ConnectionLimits) (http.Handler, error) {
	if room == nil || loop == nil || registry == nil {
		return nil, fmt.Errorf("sala, cola y registro son obligatorios")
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
		windowStart := time.Now()
		messages := 0
		for {
			messageType, payload, readErr := connection.Read(request.Context())
			if readErr != nil {
				return
			}
			now := time.Now()
			if now.Sub(windowStart) >= time.Second {
				windowStart, messages = now, 0
			}
			messages++
			if messages > limits.MaxMessagesPerSecond {
				_ = connection.Close(websocket.StatusPolicyViolation, "límite de mensajes excedido")
				return
			}
			if messageType != websocket.MessageText {
				continue
			}
			envelope, decodeErr := DecodeEnvelope(payload)
			if decodeErr != nil {
				continue
			}
			if envelope.Type == "ping" {
				if err := answerPing(request.Context(), connection, payload); err != nil {
					return
				}
				continue
			}
			if envelope.Type != "comando" {
				continue
			}
			ctx := withPlayerID(request.Context(), playerID)
			var commandErr error
			_, err = loop.Submit(ctx, func(context.Context) error {
				_, commandErr = registry.Dispatch(ctx, room, envelope)
				return commandErr
			})
			if err != nil {
				var message CommandMessage
				_ = json.Unmarshal(envelope.Body, &message)
				encoded, encodeErr := CommandErrorEnvelope(message.CommandID, err)
				if encodeErr == nil {
					if writeErr := connection.Write(request.Context(), websocket.MessageText, encoded); writeErr != nil {
						return
					}
				}
			}
		}
	}), nil
}

func WebSocketHandlerWithLimits(limits ConnectionLimits) (http.Handler, error) {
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
		windowStart := time.Now()
		messages := 0
		for {
			messageType, payload, err := connection.Read(request.Context())
			if err != nil {
				return
			}
			now := time.Now()
			if now.Sub(windowStart) >= time.Second {
				windowStart = now
				messages = 0
			}
			messages++
			if messages > limits.MaxMessagesPerSecond {
				_ = connection.Close(websocket.StatusPolicyViolation, "límite de mensajes excedido")
				return
			}
			if messageType != websocket.MessageText {
				continue
			}
			if err := answerPing(request.Context(), connection, payload); err != nil {
				return
			}
		}
	}), nil
}

func answerPing(ctx context.Context, connection *websocket.Conn, payload []byte) error {
	envelope, err := DecodeEnvelope(payload)
	if err != nil || envelope.Type != "ping" {
		return nil
	}
	encoded, err := json.Marshal(Envelope{Version: ProtocolVersion, Type: "pong", Body: envelope.Body})
	if err != nil {
		return err
	}
	return connection.Write(ctx, websocket.MessageText, encoded)
}
