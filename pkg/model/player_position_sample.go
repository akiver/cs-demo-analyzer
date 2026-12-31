package model

import (
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
)

// PlayerPositionSample is the position of an alive player taken every second, from the end of the freeze time to the
// end of the round. Unlike PlayerPosition which requires -positions to be set, samples are always exported: they are
// small enough to be kept.
type PlayerPositionSample struct {
	Tick        int            `json:"tick"`
	RoundNumber int            `json:"roundNumber"`
	SteamID64   uint64         `json:"steamId"`
	Name        string         `json:"name"`
	Side        constants.Side `json:"side"`
	X           float64        `json:"x"`
	Y           float64        `json:"y"`
	Z           float64        `json:"z"`
}
