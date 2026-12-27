package main

import (
	"encoding/json"
	"fmt"
)

type PlayerAsset struct {
	PlayerID string `json:"player_id"`
	AssetID  string `json:"asset_id"`
	Kind     string `json:"kind"`
}

type LiveEvent struct {
	EventID string      `json:"event_id"`
	Asset   PlayerAsset `json:"asset"`
	Action  string      `json:"action"`
}

type ModerationDecision struct {
	Event    LiveEvent `json:"event"`
	Approved bool      `json:"approved"`
}

func decideModeration(event LiveEvent) ModerationDecision {
	return ModerationDecision{Event: event, Approved: event.Asset.PlayerID != "" && event.Asset.AssetID != "" && event.Asset.Kind != ""}
}

func scheduleFollowUp(client *InfraiClient, decision ModerationDecision) error {
	if !decision.Approved {
		return nil
	}
	if err := client.publish("moderation-followups", decision); err != nil {
		return fmt.Errorf("publish approved asset: %w", err)
	}
	return nil
}

func encodeDecision(decision ModerationDecision) ([]byte, error) {
	return json.Marshal(decision)
}
