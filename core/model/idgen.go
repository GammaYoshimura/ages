package model

import (
	"fmt"
	"math"
)

// IDGenerator guarda el último identificador emitido. El valor cero inicia la secuencia.
type IDGenerator int

// Next emite un identificador creciente para convertirlo al tipo de la entidad.
func (generator *IDGenerator) Next() (int, error) {
	if *generator < 0 || *generator == math.MaxInt {
		return 0, fmt.Errorf("contador de identificadores fuera de rango: %d", *generator)
	}
	*generator += 1
	return int(*generator), nil
}
