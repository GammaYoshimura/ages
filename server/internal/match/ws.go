package match

import (
	"net/http"
	"time"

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
			if _, _, err := connection.Read(request.Context()); err != nil {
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
		}
	}), nil
}
