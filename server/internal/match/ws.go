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
		var writeMu sync.Mutex
		writeMessage := func(ctx context.Context, payload []byte) error {
			writeMu.Lock()
			defer writeMu.Unlock()
			return connection.Write(ctx, websocket.MessageText, payload)
		}
		unsubscribe := room.SubscribeEvents(writeMessage)
		defer unsubscribe()
		connection.SetReadLimit(limits.MaxMessageBytes)
		queryLimiter, err := NewQueryRateLimiter(limits.MaxQueriesPerSecond)
		if err != nil {
			_ = connection.Close(websocket.StatusInternalError, "configuración de límite inválida")
			return
		}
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
				if err := answerPing(request.Context(), connection, payload, writeMessage); err != nil {
					return
				}
				continue
			}
			if envelope.Type == "consulta" {
				var query QueryMessage
				_ = json.Unmarshal(envelope.Body, &query)
				if !queryLimiter.Allow(now) {
					encoded, encodeErr := QueryErrorEnvelope(query.QueryID, QueryRateLimitCode, "límite de consultas por segundo excedido")
					if encodeErr != nil || writeMessage(request.Context(), encoded) != nil {
						return
					}
					continue
				}
				ctx := withPlayerID(request.Context(), playerID)
				body, err := registry.Dispatch(ctx, room, envelope)
				if err != nil {
					continue
				}
				encoded, err := json.Marshal(Envelope{Version: ProtocolVersion, Type: "respuesta_consulta", Body: body})
				if err != nil || writeMessage(request.Context(), encoded) != nil {
					return
				}
				continue
			}
			if envelope.Type == "resincronizar" {
				var resyncRequest ResyncRequest
				if json.Unmarshal(envelope.Body, &resyncRequest) != nil {
					continue
				}
				var completeState []byte
				_, err := loop.Submit(request.Context(), func(context.Context) error {
					var needsResync bool
					var resyncErr error
					completeState, needsResync, resyncErr = room.ResyncMessage(resyncRequest, playerID)
					if !needsResync {
						completeState = nil
					}
					return resyncErr
				})
				if err != nil {
					continue
				}
				if len(completeState) > 0 && writeMessage(request.Context(), completeState) != nil {
					return
				}
				continue
			}
			if envelope.Type != "comando" {
				continue
			}
			ctx := withPlayerID(request.Context(), playerID)
			_, err = loop.Submit(ctx, func(context.Context) error {
				emitted, dispatchErr := registry.Dispatch(ctx, room, envelope)
				if dispatchErr != nil {
					return dispatchErr
				}
				var emittedEvents []events.Event
				if err := json.Unmarshal(emitted, &emittedEvents); err != nil {
					return fmt.Errorf("decodificar eventos emitidos: %w", err)
				}
				return room.BroadcastEvents(ctx, emittedEvents)
			})
			if err != nil {
				var message CommandMessage
				_ = json.Unmarshal(envelope.Body, &message)
				encoded, encodeErr := CommandErrorEnvelope(message.CommandID, err)
				if encodeErr == nil {
					if writeErr := writeMessage(request.Context(), encoded); writeErr != nil {
						return
					}
				}
				continue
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

func answerPing(ctx context.Context, connection *websocket.Conn, payload []byte, writeMessage ...func(context.Context, []byte) error) error {
	envelope, err := DecodeEnvelope(payload)
	if err != nil || envelope.Type != "ping" {
		return nil
	}
	encoded, err := json.Marshal(Envelope{Version: ProtocolVersion, Type: "pong", Body: envelope.Body})
	if err != nil {
		return err
	}
	if len(writeMessage) > 0 {
		return writeMessage[0](ctx, encoded)
	}
	return connection.Write(ctx, websocket.MessageText, encoded)
}
