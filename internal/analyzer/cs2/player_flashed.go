package cs2

import (
	"github.com/akiver/cs-demo-analyzer/internal/math"
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
	common "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/cs"
	events "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
)

func isPlayerFacingFlashbang(player *common.Player, projectile *common.GrenadeProjectile) bool {
	if projectile == nil {
		return true
	}

	viewDirection := math.ViewDirection(float64(player.ViewDirectionX()), float64(player.ViewDirectionY()))
	eyes, _ := player.PositionEyes()
	toFlashbang := projectile.Position().Sub(eyes)

	return viewDirection.Dot(toFlashbang) > 0
}

func newPlayerFlashed(analyzer *Analyzer, event events.PlayerFlashed) *PlayerFlashed {
	return &PlayerFlashed{
		Tick:                     analyzer.currentTick(),
		RoundNumber:              analyzer.currentRound.Number,
		Duration:                 float32(event.Player.FlashDuration().Seconds()),
		FlashedName:              event.Player.Name(),
		FlashedSteamID64:         event.Player.SteamID64(),
		FlashedSide:              constants.Side(event.Player.Team()),
		IsFlashedControllingBot:  event.Player.IsControllingBot(),
		FlasherName:              event.Attacker.Name(),
		FlasherSteamID64:         event.Attacker.SteamID64(),
		FlasherSide:              constants.Side(event.Attacker.Team()),
		IsFlasherControllingBot:  event.Attacker.IsControllingBot(),
		IsFlashedFacingFlashbang: isPlayerFacingFlashbang(event.Player, event.Projectile),
	}
}
