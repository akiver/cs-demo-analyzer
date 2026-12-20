package cs2

import (
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
)

func newChickenDeath(tick int, roundNumber int, killerSteamID uint64, weaponName constants.WeaponName) *ChickenDeath {
	chickenDeath := &ChickenDeath{
		Tick:          tick,
		RoundNumber:   roundNumber,
		WeaponName:    weaponName,
		KillerSteamID: killerSteamID,
	}

	return chickenDeath
}
