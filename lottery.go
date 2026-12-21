package main

import (
	"math/rand/v2"
	"slices"
)

func generatePairs(ids []int) ([]Pair, error) {
	if len(ids) < 2 {
		return nil, ErrTooFewParticipants
	}
	seen := make(map[int]bool)
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			return nil, ErrDuplicateID
		}
		seen[id] = true
	}
	pairs := make([]Pair, 0, len(ids))
	receivers := slices.Clone(ids)
	for range 100 {
		rand.Shuffle(len(receivers), func(i, j int) {
			receivers[i], receivers[j] = receivers[j], receivers[i]
		})
		valid := true
		for i := range len(ids) {
			if ids[i] == receivers[i] {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		for i := range len(ids) {
			pairs = append(pairs, Pair{ids[i], receivers[i]})
		}
		rand.Shuffle(len(pairs), func(i, j int) {
			pairs[i], pairs[j] = pairs[j], pairs[i]
		})
		return pairs, nil
	}
	return nil, ErrGenerationFailed
}
