package data

import "fmt"

// AdvantageTable provides validated lookups for the attacker/defender matrix.
type AdvantageTable map[string]map[string]*float64

func NewAdvantageTable(values map[string]map[string]*float64) AdvantageTable {
	copyTable := make(AdvantageTable, len(values))
	for attacker, row := range values {
		copyRow := make(map[string]*float64, len(row))
		for defender, multiplier := range row {
			if multiplier == nil {
				copyRow[defender] = nil
				continue
			}
			value := *multiplier
			copyRow[defender] = &value
		}
		copyTable[attacker] = copyRow
	}
	return copyTable
}

func (table AdvantageTable) Multiplier(attackerType, defenderType string) (float64, error) {
	row, exists := table[attackerType]
	if !exists {
		return 0, fmt.Errorf("tipo atacante desconocido: %q", attackerType)
	}
	multiplier, exists := row[defenderType]
	if !exists {
		return 0, fmt.Errorf("tipo defensor desconocido para la matriz de ventajas: %q", defenderType)
	}
	if multiplier == nil {
		return 0, fmt.Errorf("multiplicador pendiente para atacante %q y defensor %q", attackerType, defenderType)
	}
	return *multiplier, nil
}
