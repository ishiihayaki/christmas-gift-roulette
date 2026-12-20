package main

func generatePairs(ids []int) ([]Pair, error) {
	pairs := make([]Pair, 0, len(ids))
	pairs = append(pairs, Pair{ids[0], ids[1]})
	pairs = append(pairs, Pair{ids[1], ids[0]})
	return pairs, nil
}
