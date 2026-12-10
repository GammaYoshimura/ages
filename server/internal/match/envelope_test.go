package match_test

import (
	"errors"
	"testing"

	"edades/server/internal/match"
)

func TestEnvelope(t *testing.T) {
	got, err := match.DecodeEnvelope([]byte(`{"v":0,"tipo":"ping","cuerpo":{"marca":"latido-1"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != match.ProtocolVersion || got.Type != "ping" || string(got.Body) != `{"marca":"latido-1"}` {
		t.Fatalf("sobre decodificado = %+v", got)
	}

	_, err = match.DecodeEnvelope([]byte(`{"v":1,"tipo":"ping","cuerpo":{}}`))
	var envelopeErr *match.EnvelopeError
	if !errors.As(err, &envelopeErr) || envelopeErr.Code != "VERSION_NO_SOPORTADA" || envelopeErr.MinVersion != 0 || envelopeErr.MaxVersion != 0 {
		t.Fatalf("error de versión = %v", err)
	}
	for _, encoded := range []string{`{`, `{"v":0,"cuerpo":{}}`, `{"v":0,"tipo":"ping"}`, `{"v":0,"tipo":"ping","cuerpo":[]}`, `{"v":0,"tipo":"ping","cuerpo":{}} {}`} {
		if _, err := match.DecodeEnvelope([]byte(encoded)); err == nil {
			t.Errorf("se aceptó un sobre inválido: %s", encoded)
		}
	}
}
