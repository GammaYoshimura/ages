package match

import (
	"sync"

	"edades/core/model"
)

type reachableCacheKey struct {
	unitID model.UnitID
	turn   int
}

type reachableCache struct {
	mu           sync.Mutex
	version      uint64
	entries      map[reachableCacheKey]map[model.Pos]int
	calculations uint64
}

func newReachableCache() *reachableCache {
	return &reachableCache{entries: make(map[reachableCacheKey]map[model.Pos]int)}
}

func (cache *reachableCache) currentVersion() uint64 {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	return cache.version
}

func (cache *reachableCache) invalidate() {
	cache.mu.Lock()
	cache.version++
	clear(cache.entries)
	cache.mu.Unlock()
}

func (cache *reachableCache) getOrCompute(version uint64, key reachableCacheKey, compute func() (map[model.Pos]int, error)) (map[model.Pos]int, error) {
	cache.mu.Lock()
	if version == cache.version {
		if cached, exists := cache.entries[key]; exists {
			result := cloneCosts(cached)
			cache.mu.Unlock()
			return result, nil
		}
	}
	cache.calculations++
	result, err := compute()
	if err == nil && version == cache.version {
		cache.entries[key] = cloneCosts(result)
	}
	cache.mu.Unlock()
	return result, err
}

func cloneCosts(costs map[model.Pos]int) map[model.Pos]int {
	copyCosts := make(map[model.Pos]int, len(costs))
	for position, cost := range costs {
		copyCosts[position] = cost
	}
	return copyCosts
}
