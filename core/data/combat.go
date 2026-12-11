package data

type CombatDefinition struct {
	RandomFactor FloatRange `json:"factorAleatorio"`
}

type FloatRange struct {
	Minimum *float64 `json:"minimo"`
	Maximum *float64 `json:"maximo"`
}
