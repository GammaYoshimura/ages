package match

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

const ProtocolVersion = 0

type Envelope struct {
	Version int             `json:"v"`
	Type    string          `json:"tipo"`
	Body    json.RawMessage `json:"cuerpo"`
}

type EnvelopeError struct {
	Code       string
	Reason     string
	MinVersion int
	MaxVersion int
}

func (err *EnvelopeError) Error() string {
	return fmt.Sprintf("%s: %s", err.Code, err.Reason)
}

func DecodeEnvelope(encoded []byte) (Envelope, error) {
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	var envelope Envelope
	if err := decoder.Decode(&envelope); err != nil {
		return Envelope{}, fmt.Errorf("decodificar sobre: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return Envelope{}, fmt.Errorf("contenido adicional después del sobre")
	}
	if envelope.Version != ProtocolVersion {
		return Envelope{}, &EnvelopeError{
			Code:       "VERSION_NO_SOPORTADA",
			Reason:     fmt.Sprintf("versión %d no admitida", envelope.Version),
			MinVersion: ProtocolVersion,
			MaxVersion: ProtocolVersion,
		}
	}
	if envelope.Type == "" {
		return Envelope{}, fmt.Errorf("falta el tipo del mensaje")
	}
	body := bytes.TrimSpace(envelope.Body)
	if len(body) == 0 || body[0] != '{' {
		return Envelope{}, fmt.Errorf("el cuerpo del mensaje debe ser un objeto JSON")
	}
	return envelope, nil
}
