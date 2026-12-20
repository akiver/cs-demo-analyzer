package cs2

import (
	"github.com/akiver/cs-demo-analyzer/internal/converters"
	common "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/cs"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
)

func newBombDefused(analyzer *Analyzer, event events.BombDefused) *BombDefused {
	parser := analyzer.parser
	player := event.Player

	counterTerroristAliveCount := 0
	terroristAliveCount := 0
	for _, player := range parser.GameState().Participants().Playing() {
		if !player.IsAlive() {
			continue
		}
		if player.Team() == common.TeamCounterTerrorists {
			counterTerroristAliveCount++
		} else if player.Team() == common.TeamTerrorists {
			terroristAliveCount++
		}
	}

	return &BombDefused{
		Frame:                      parser.CurrentFrame(),
		Tick:                       analyzer.currentTick(),
		RoundNumber:                analyzer.currentRound.Number,
		DefuserName:                player.Name(),
		DefuserSteamID64:           player.SteamID64(),
		IsPlayerControllingBot:     player.IsControllingBot(),
		Site:                       converters.BombsiteToString(event.Site),
		X:                          player.Position().X,
		Y:                          player.Position().Y,
		Z:                          player.Position().Z,
		CounterTerroristAliveCount: counterTerroristAliveCount,
		TerroristAliveCount:        terroristAliveCount,
	}
}
