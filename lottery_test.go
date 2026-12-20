package main

import "testing"git add model.go lottery.go lottery_test.go

func TestGeneratePairsTwoParticipants(t *testing.T) {
	ids := []int{1, 2}

	pairs, err := generatePairs(ids)

	if err != nil {
		t.Fatalf("抽選に失敗しました: %v", err)
	}
	if len(pairs) != 2 {
		t.Fatalf("ペア数が不正です: %d", len(pairs))
	}
	giverCount := make([]int, len(ids)+1)
	receiverCount := make([]int, len(ids)+1)
	for _, pair := range pairs {
		if pair.GiverID == pair.ReceiverID {
			t.Errorf("自己交換が発生しています")
		}
		if pair.GiverID <= 0 || len(ids) < pair.GiverID || pair.ReceiverID <= 0 || len(ids) < pair.ReceiverID {
			t.Fatalf("不正なIDです: %+v", pair)
		}
		giverCount[pair.GiverID]++
		receiverCount[pair.ReceiverID]++
	}
	for _, id := range ids {
		if giverCount[id] != 1 {
			t.Errorf("交換できていない人がいます")
		}
	}
	for _, id := range ids {
		if receiverCount[id] != 1 {
			t.Errorf("交換できていない人がいます")
		}
	}
}
