package match

import (
	"net/http"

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
