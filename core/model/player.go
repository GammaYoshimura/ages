package model

type Player struct {
	ID           PlayerID       `json:"id"`
	LastSequence *uint64        `json:"ultimaSecuencia,omitempty"`
	Resources    map[string]int `json:"recursos"`
	Age          string         `json:"edad"`
	Technologies []string       `json:"tecnologias"`
	Vision       [][]bool       `json:"vision"`
}
