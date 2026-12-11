package data

type CombatDefinition struct {
	RandomFactor FloatRange            `json:"factorAleatorio"`
	AttackRange  AttackRangeDefinition `json:"rangoAtaque"`
}

type FloatRange struct {
	Minimum *float64 `json:"minimo"`
	Maximum *float64 `json:"maximo"`
}

type DistanceMetric string

const (
	DistanceManhattan DistanceMetric = "manhattan"
	DistanceChebyshev DistanceMetric = "chebyshev"
)

type AttackRangeDefinition struct {
	Metric  *DistanceMetric `json:"metrica"`
	Minimum *int            `json:"minimo"`
	Maximum *int            `json:"maximo"`
}
