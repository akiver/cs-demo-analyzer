package model

// NoTimeToDamage is the value of a time to damage/kill that is not available.
const NoTimeToDamage = -1

// timeToDamageStat aggregates times to damage/kill with stat, NoTimeToDamage when there are none.
func timeToDamageStat(times []int, stat func([]int) float32) float32 {
	if len(times) == 0 {
		return NoTimeToDamage
	}

	return stat(times)
}
