package match

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"edades/core/model"
)

type playerIDContextKey struct{}

func withPlayerID(ctx context.Context, playerID model.PlayerID) context.Context {
	return context.WithValue(ctx, playerIDContextKey{}, playerID)
}

func playerIDFromContext(ctx context.Context) (model.PlayerID, bool) {
	playerID, ok := ctx.Value(playerIDContextKey{}).(model.PlayerID)
	return playerID, ok
}

func RegisterCoreCommands(registry *Registry) error {
	return registry.Register("comando", func(ctx context.Context, room *Room, body json.RawMessage) (json.RawMessage, error) {
		playerID, ok := playerIDFromContext(ctx)
		if !ok {
			return nil, fmt.Errorf("falta el jugador autenticado de la conexión")
		}
		var message CommandMessage
		if err := json.Unmarshal(body, &message); err != nil {
			return nil, fmt.Errorf("decodificar comando: %w", err)
		}
		switch message.Command {
		case "MOVER", "FINALIZAR_DIA", "RENDIRSE":
		default:
			return nil, fmt.Errorf("comando no admitido: %q", message.Command)
		}
		nowMS := time.Now().UnixMilli()
		command := message.RuleCommand(playerID, &nowMS)
		emitted, err := room.apply(command)
		if err != nil {
			return nil, err
		}
		encoded, err := json.Marshal(emitted)
		if err != nil {
			return nil, err
		}
		return encoded, nil
	})
}
