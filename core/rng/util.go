package rng

// IntN obtiene un entero uniforme del intervalo [0, n).
// n debe ser positivo.
func (generator *RNG) IntN(n int) int {
	if n <= 0 {
		panic("el límite de IntN debe ser positivo")
	}
	return int(generator.bounded(uint64(n)))
}

// RangeInt obtiene un entero uniforme del intervalo [min, max).
// min debe ser menor que max.
func (generator *RNG) RangeInt(min, max int) int {
	if min >= max {
		panic("el límite inferior de RangeInt debe ser menor que el superior")
	}
	span := uint64(max) - uint64(min)
	return int(uint64(min) + generator.bounded(span))
}

func (generator *RNG) bounded(bound uint64) uint64 {
	// Descartar el resto inferior deja un número múltiplo de bound de posibles valores.
	threshold := -bound % bound
	for {
		high, low := generator.Uint32(), generator.Uint32()
		value := uint64(high)<<32 | uint64(low)
		if value >= threshold {
			return value % bound
		}
	}
}
