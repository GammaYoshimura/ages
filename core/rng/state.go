package rng

// State contiene los 64 bits necesarios para reanudar la secuencia del flujo fijo.
type State uint64

// State devuelve el estado actual sin consumir un valor de la secuencia.
func (generator RNG) State() State {
	return State(generator.state)
}

// FromState restaura un generador en el punto exacto en que se guardó.
func FromState(state State) RNG {
	return RNG{state: uint64(state)}
}
