package cs2

import (
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
	"github.com/golang/geo/r3"

	events "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
	st "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/sendtables"
)

func newShot(analyzer *Analyzer, event events.WeaponFire) *Shot {
	shooter := event.Shooter
	if shooter == nil {
		return nil
	}

	var weaponEntity *st.Entity
	activeWeapon := shooter.ActiveWeapon()
	if activeWeapon != nil {
		weaponEntity = activeWeapon.Entity()
	} else if event.Weapon.Entity() != nil {
		weaponEntity = event.Weapon.Entity()
	}

	var recoilIndex float32
	if weaponEntity != nil {
		if prop, exists := weaponEntity.PropertyValue("m_flRecoilIndex"); exists {
			recoilIndex = prop.Float()
		}
	}

	var aimPunchAngle r3.Vector
	var viewPunchAngle r3.Vector
	if analyzer.isSource2 {
		pawnEntity := shooter.PlayerPawnEntity()
		// This prop may not exist with demos after the Animgraph 2 update
		if prop, exists := pawnEntity.PropertyValue("m_aimPunchAngle"); exists {
			aimPunchAngle = prop.R3Vec()
		}

		// This prop may not exist with demos coming from the early CS2 limited test
		if prop, exists := pawnEntity.PropertyValue("m_pCameraServices.m_vecCsViewPunchAngle"); exists {
			viewPunchAngle = prop.R3Vec()
		}
	} else {
		aimPunchAngle = shooter.Entity().MustPropertyValue("localdata.m_Local.m_aimPunchAngle").R3Vec()
		viewPunchAngle = shooter.Entity().MustPropertyValue("localdata.m_Local.m_viewPunchAngle").R3Vec()
	}

	velocity := shooter.Velocity()

	return &Shot{
		Frame:                  analyzer.parser.CurrentFrame(),
		Tick:                   analyzer.currentTick(),
		RoundNumber:            analyzer.currentRound.Number,
		WeaponName:             equipmentToWeaponName[event.Weapon.Type()],
		WeaponID:               event.Weapon.UniqueID().String(),
		ProjectileID:           noProjectileID,
		X:                      shooter.Position().X,
		Y:                      shooter.Position().Y,
		Z:                      shooter.Position().Z,
		PlayerName:             shooter.Name(),
		PlayerSteamID64:        shooter.SteamID64(),
		PlayerTeamName:         analyzer.match.Team(constants.Side(shooter.Team())).Name,
		PlayerSide:             constants.Side(shooter.Team()),
		IsPlayerControllingBot: shooter.IsControllingBot(),
		PlayerVelocityX:        velocity.X,
		PlayerVelocityY:        velocity.Y,
		PlayerVelocityZ:        velocity.Z,
		Yaw:                    shooter.ViewDirectionX(),
		Pitch:                  shooter.ViewDirectionY(),
		RecoilIndex:            recoilIndex,
		AimPunchAngleX:         aimPunchAngle.X,
		AimPunchAngleY:         aimPunchAngle.Y,
		ViewPunchAngleX:        viewPunchAngle.X,
		ViewPunchAngleY:        viewPunchAngle.Y,
	}
}
