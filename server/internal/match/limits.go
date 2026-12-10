package match

import "fmt"

type ConnectionLimits struct {
	MaxMessageBytes      int64
	MaxMessagesPerSecond int
}

func (limits ConnectionLimits) Validate() error {
	if limits.MaxMessageBytes < 1 {
		return fmt.Errorf("el tamaño máximo de mensaje debe ser positivo")
	}
	if limits.MaxMessagesPerSecond < 1 {
		return fmt.Errorf("el límite de mensajes por segundo debe ser positivo")
	}
	return nil
}
