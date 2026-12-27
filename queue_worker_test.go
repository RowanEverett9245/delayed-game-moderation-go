package main

import "testing"

func TestDecideModeration(t *testing.T) {
	tests := []struct {
		name     string
		event    LiveEvent
		approved bool
	}{
		{"complete player asset", LiveEvent{EventID: "e-1", Asset: PlayerAsset{PlayerID: "p-7", AssetID: "skin-2", Kind: "skin"}}, true},
		{"missing player", LiveEvent{EventID: "e-2", Asset: PlayerAsset{AssetID: "skin-2", Kind: "skin"}}, false},
		{"missing asset id", LiveEvent{EventID: "e-3", Asset: PlayerAsset{PlayerID: "p-7", Kind: "skin"}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := decideModeration(tt.event).Approved; got != tt.approved {
				t.Fatalf("approved = %v, want %v", got, tt.approved)
			}
		})
	}
}
