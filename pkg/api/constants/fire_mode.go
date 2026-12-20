package constants

// A weapon has its own accuracy and recoil values in each mode.
type FireMode int

const (
	FireModePrimary FireMode = 0
	// The silencer is on, the weapon fires in bursts or the player is scoped.
	FireModeSecondary FireMode = 1
)
