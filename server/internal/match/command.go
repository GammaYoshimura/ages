package match

import (
	"encoding/json"
	"errors"
	"fmt"

	"edades/core/model"
	"edades/core/rules"
)

type CommandMessage struct {
	CommandID   string        `json:"idComando"`
	Sequence    uint64        `json:"seq"`
	Command     string        `json:"comando"`
	UnitID      *model.UnitID `json:"idUnidad,omitempty"`
	TargetID    *model.UnitID `json:"idObjetivo,omitempty"`
	Destination *model.Pos    `json:"destino,omitempty"`
}

func (message CommandMessage) RuleCommand(player model.PlayerID, nowMS *int64) rules.Command {
	return rules.Command{
		Type:        message.Command,
		PlayerID:    player,
		UnitID:      message.UnitID,
		TargetID:    message.TargetID,
		Destination: message.Destination,
		Sequence:    message.Sequence,
		NowMS:       nowMS,
	}
}

type CommandErrorMessage struct {
	CommandID string `json:"idComando"`
	Code      string `json:"codigo"`
	Reason    string `json:"motivo"`
}

func CommandErrorEnvelope(commandID string, err error) ([]byte, error) {
	var commandErr *rules.CommandError
	if !errors.As(err, &commandErr) {
		return nil, fmt.Errorf("el error no es un error de comando del núcleo: %w", err)
	}
	body, marshalErr := json.Marshal(CommandErrorMessage{
		CommandID: commandID,
		Code:      string(commandErr.Code),
		Reason:    commandErr.Reason,
	})
	if marshalErr != nil {
		return nil, marshalErr
	}
	return json.Marshal(Envelope{Version: ProtocolVersion, Type: "error_comando", Body: body})
}
