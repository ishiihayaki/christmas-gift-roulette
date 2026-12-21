package main

import (
	"errors"
	"testing"
)

func TestGeneratePairs(t *testing.T) {
	tests := []struct {
		name string
		ids  []int
	}{
		{"2人の場合", []int{1, 2}},
		{"3人の場合", []int{1, 2, 3}},
		{"4人の場合", []int{1, 2, 3, 4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pairs, err := generatePairs(tt.ids)
			if err != nil {
				t.Fatalf("抽選に失敗しました: %v", err)
			}
			if len(pairs) != len(tt.ids) {
				t.Fatalf("ペア数が不正です: %d", len(pairs))
			}
			giverCount := make([]int, len(tt.ids)+1)
			receiverCount := make([]int, len(tt.ids)+1)
			for _, pair := range pairs {
				if pair.GiverID == pair.ReceiverID {
					t.Errorf("自己交換が発生しています")
				}
				if pair.GiverID <= 0 || len(tt.ids) < pair.GiverID || pair.ReceiverID <= 0 || len(tt.ids) < pair.ReceiverID {
					t.Fatalf("不正なIDです: %+v", pair)
				}
				giverCount[pair.GiverID]++
				receiverCount[pair.ReceiverID]++
			}
			for _, id := range tt.ids {
				if giverCount[id] != 1 {
					t.Errorf("交換できていない人がいます")
				}
			}
			for _, id := range tt.ids {
				if receiverCount[id] != 1 {
					t.Errorf("交換できていない人がいます")
				}
			}
		})
	}
}

func TestGeneratePairsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		ids     []int
		wantErr error
	}{
		{"参加者0人", []int{}, ErrTooFewParticipants},
		{"参加者1人", []int{1}, ErrTooFewParticipants},
		{"ID重複", []int{1, 1, 2}, ErrDuplicateID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pairs, err := generatePairs(tt.ids)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("期待したエラー: %v, 実際: %v", tt.wantErr, err)
			}
			if pairs != nil {
				t.Errorf("エラー時にペアが返されました: %+v", pairs)
			}
		})
	}
}
