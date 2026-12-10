// Package httpapi provides the HTTP endpoints for the game server.
package httpapi

import (
	"net/http"

	"edades/server/internal/lobby"
)

func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /salud", health)
	return mux
}

func NewHandler() (http.Handler, func(), error) {
	manager, err := lobby.NewManager()
	if err != nil {
		return nil, nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /salud", health)
	manager.Register(mux)
	return mux, manager.Close, nil
}

func health(response http.ResponseWriter, _ *http.Request) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.WriteHeader(http.StatusOK)
	_, _ = response.Write([]byte("{\"estado\":\"ok\"}\n"))
}
