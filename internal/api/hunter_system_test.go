package api

import (
	"testing"
)

func TestHunterRankProgression(t *testing.T) {
	cases := []struct {
		level    int
		expected string
	}{
		{1, "E"},
		{5, "E"},
		{9, "E"},
		{10, "D"},
		{19, "D"},
		{20, "C"},
		{29, "C"},
		{30, "B"},
		{39, "B"},
		{40, "A"},
		{49, "A"},
		{50, "S"},
		{69, "S"},
		{70, "National"},
		{89, "National"},
		{90, "Monarch"},
		{99, "Monarch"},
	}

	for _, tc := range cases {
		rank := hunterRankFromLevel(tc.level)
		if rank != tc.expected {
			t.Errorf("level %d: expected rank %s, got %s", tc.level, tc.expected, rank)
		}
	}
}

func TestLevelFromXPFormula(t *testing.T) {
	// Formula: level = floor(sqrt(xp/50)) + 1
	cases := []struct {
		xp            int
		expectedLevel int
	}{
		{0, 1},
		{49, 1},
		{50, 2},
		{199, 2},
		{200, 3},
		{450, 4},
		{5000, 11},
	}

	for _, tc := range cases {
		level, _, _ := levelFromXP(tc.xp)
		if level != tc.expectedLevel {
			t.Errorf("xp %d: expected level %d, got %d", tc.xp, tc.expectedLevel, level)
		}
	}
}
