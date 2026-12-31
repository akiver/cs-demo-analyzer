package model

import (
	"testing"
)

func TestTimeToDamageStat(t *testing.T) {
	stat := func([]int) float32 { return 42 }
	if got := timeToDamageStat(nil, stat); got != NoTimeToDamage {
		t.Errorf("stat of no times = %v, want %d", got, NoTimeToDamage)
	}
	if got := timeToDamageStat([]int{100}, stat); got != 42 {
		t.Errorf("stat = %v, want 42", got)
	}
}
