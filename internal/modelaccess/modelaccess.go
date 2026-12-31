// Package modelaccess gives the analyzers and pkg/api access to the operations of pkg/model that aren't part of its
// public API: resetting and finalising a match while it's analyzed, and the fields used only to group positions.
package modelaccess

import (
	"github.com/akiver/cs-demo-analyzer/internal/modelaccess/hooks"
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
	"github.com/akiver/cs-demo-analyzer/pkg/model"
)

func ResetMatch(match *model.Match) {
	hooks.ResetMatch.(func(*model.Match))(match)
}

func ResetRound(match *model.Match, roundNumber int) {
	hooks.ResetRound.(func(*model.Match, int))(match, roundNumber)
}

func InitTeams(match *model.Match) {
	hooks.InitTeams.(func(*model.Match))(match)
}

func SwapTeams(match *model.Match) {
	hooks.SwapTeams.(func(*model.Match))(match)
}

func ComputeResultStats(match *model.Match) {
	hooks.ComputeResultStats.(func(*model.Match))(match)
}

func DeleteIncompleteRounds(match *model.Match) {
	hooks.DeleteIncompleteRounds.(func(*model.Match))(match)
}

// SetGameModeStr overrides the game mode string, for sources that run competitive matches.
func SetGameModeStr(match *model.Match, gameModeStr constants.GameModeStr) {
	hooks.SetGameModeStr.(func(*model.Match, constants.GameModeStr))(match, gameModeStr)
}

// MatchJSON returns the value the match is marshalled as.
func MatchJSON(match *model.Match) model.MatchJSON {
	return hooks.MatchJSON.(func(*model.Match) model.MatchJSON)(match)
}

func ResetPlayer(player *model.Player) {
	hooks.ResetPlayer.(func(*model.Player))(player)
}

// SetPlayerMatch sets the match the player belongs to, used for its computed values.
func SetPlayerMatch(player *model.Player, match *model.Match) {
	hooks.SetPlayerMatch.(func(*model.Player, *model.Match))(player, match)
}

// SetRoundMatch sets the match the round belongs to, used for its computed values.
func SetRoundMatch(round *model.Round, match *model.Match) {
	hooks.SetRoundMatch.(func(*model.Round, *model.Match))(round, match)
}

// ChickenID returns the unique ID of the chicken in the match, used to group positions by chicken.
func ChickenID(position *model.ChickenPosition) int {
	return hooks.ChickenID.(func(*model.ChickenPosition) int)(position)
}

func SetChickenID(position *model.ChickenPosition, chickenID int) {
	hooks.SetChickenID.(func(*model.ChickenPosition, int))(position, chickenID)
}

// HostageEntity returns the entity ID and serial number of the hostage, used to group positions by hostage.
func HostageEntity(position *model.HostagePosition) (entityID int, serialNum int) {
	return hooks.HostageEntity.(func(*model.HostagePosition) (int, int))(position)
}

func SetHostageEntity(position *model.HostagePosition, entityID int, serialNum int) {
	hooks.SetHostageEntity.(func(*model.HostagePosition, int, int))(position, entityID, serialNum)
}

// SetIsUtilityDamage sets whether the damage counts as utility damage, used for the players' computed values.
func SetIsUtilityDamage(damage *model.Damage, isUtilityDamage bool) {
	hooks.SetIsUtilityDamage.(func(*model.Damage, bool))(damage, isUtilityDamage)
}

// Avenges reports whether the kill revenged the victim of a previous kill of the round.
func Avenges(kill *model.Kill, previousKill *model.Kill) bool {
	return hooks.Avenges.(func(*model.Kill, *model.Kill) bool)(kill, previousKill)
}

// SpoolPositions stores the positions of the rounds that are over in a temporary file instead of keeping them in
// memory, the match must be closed with ClosePositionsSpool once exported.
func SpoolPositions(match *model.Match) error {
	return hooks.SpoolPositions.(func(*model.Match) error)(match)
}

// SpillPositions moves the positions in memory to the spool as the positions of the round, when they are spooled.
func SpillPositions(match *model.Match, roundNumber int) {
	hooks.SpillPositions.(func(*model.Match, int))(match, roundNumber)
}

// PositionsSpoolError returns the first error that occurred while spooling positions.
func PositionsSpoolError(match *model.Match) error {
	return hooks.PositionsSpoolError.(func(*model.Match) error)(match)
}

// ClosePositionsSpool deletes the temporary file of the positions spooled during the analysis, if any.
func ClosePositionsSpool(match *model.Match) error {
	return hooks.ClosePositionsSpool.(func(*model.Match) error)(match)
}

// The Each*Positions functions call fn with the positions of the match in frame order, a chunk at a time, including the
// spooled ones which aren't in the match's slices.

func EachPlayerPositions(match *model.Match, fn func(positions []*model.PlayerPosition) error) error {
	return hooks.EachPlayerPositions.(func(*model.Match, func([]*model.PlayerPosition) error) error)(match, fn)
}

func EachGrenadePositions(match *model.Match, fn func(positions []*model.GrenadePosition) error) error {
	return hooks.EachGrenadePositions.(func(*model.Match, func([]*model.GrenadePosition) error) error)(match, fn)
}

func EachInfernoPositions(match *model.Match, fn func(positions []*model.InfernoPosition) error) error {
	return hooks.EachInfernoPositions.(func(*model.Match, func([]*model.InfernoPosition) error) error)(match, fn)
}

func EachChickenPositions(match *model.Match, fn func(positions []*model.ChickenPosition) error) error {
	return hooks.EachChickenPositions.(func(*model.Match, func([]*model.ChickenPosition) error) error)(match, fn)
}

func EachHostagePositions(match *model.Match, fn func(positions []*model.HostagePosition) error) error {
	return hooks.EachHostagePositions.(func(*model.Match, func([]*model.HostagePosition) error) error)(match, fn)
}
