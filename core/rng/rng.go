// Package rng proporciona el generador determinista de la simulación.
package rng

import "math/bits"

const (
	multiplier     uint64 = 6364136223846793005
	streamSelector uint64 = 54
	increment             = streamSelector<<1 | 1
)

// RNG genera la secuencia PCG32 XSH-RR del flujo fijo de edades.
type RNG struct {
	state uint64
}

// New inicializa el generador PCG32 a partir de la semilla de la partida.
func New(seed uint64) RNG {
	return RNG{state: advance(increment + seed)}
}

// Uint32 avanza el generador y devuelve el siguiente valor de la secuencia.
func (generator *RNG) Uint32() uint32 {
	state := generator.state
	generator.state = advance(state)
	word := uint32((state ^ (state >> 18)) >> 27)
	return bits.RotateLeft32(word, -int(state>>59))
}

func advance(state uint64) uint64 {
	return state*multiplier + increment
}
