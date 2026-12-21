package main

func candidateIDs(s Session) []int {
	out := []int{}
	if s.Status != Ready && s.Status != ResultConfirmed {
		return out
	}
	remaining := s.Pairs[s.CurrentIndex:]
	giver := remaining[0].GiverID
	used := map[int]bool{}
	for _, p := range s.Pairs[:s.CurrentIndex] {
		used[p.ReceiverID] = true
	}
	for _, p := range s.Participants {
		if used[p.ID] || p.ID == giver {
			continue
		}
		// 最後の1人に自分自身が残る選択肢だけを除外する。
		// 残り2人以上なら、自己交換禁止だけの条件では必ず割り当て可能。
		if len(remaining) == 2 {
			last := remaining[1].GiverID
			if !used[last] && last != p.ID {
				continue
			}
		}
		out = append(out, p.ID)
	}
	return out
}
