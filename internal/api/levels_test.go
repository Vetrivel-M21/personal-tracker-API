package api

import "testing"

func TestAscensionTierBoundariesAndCap99(t *testing.T) {
	cases := []struct {
		level    int
		wantRank string
		wantName string
	}{
		{1, "E", "Awakening"},
		{9, "E", "Awakening"},
		{10, "D", "Initiate"},
		{19, "D", "Initiate"},
		{20, "C", "Vanguard"},
		{29, "C", "Vanguard"},
		{30, "B", "Elite"},
		{39, "B", "Elite"},
		{40, "A", "Champion"},
		{49, "A", "Champion"},
		{50, "S", "Paragon"},
		{59, "S", "Paragon"},
		{60, "SS", "Titan"},
		{69, "SS", "Titan"},
		{70, "SSS", "Legend"},
		{79, "SSS", "Legend"},
		{80, "Apex", "Apex"},
		{89, "Apex", "Apex"},
		{90, "Mythic", "Mythic"},
		{98, "Mythic", "Mythic"},
		{99, "Ascended", "Ascended"},
	}

	for _, tc := range cases {
		tier := tierForLevel(tc.level)
		if tier.Rank != tc.wantRank || tier.Name != tc.wantName {
			t.Errorf("level %d: got (%s, %s), want (%s, %s)", tc.level, tier.Rank, tier.Name, tc.wantRank, tc.wantName)
		}
		if got := hunterRankFromLevel(tc.level); got != tc.wantRank {
			t.Errorf("hunterRankFromLevel(%d): got %s, want %s", tc.level, got, tc.wantRank)
		}
	}

	// Level capped at 99 even when XP far exceeds level 99 threshold
	lvl, into, _ := levelFromXP(10000000)
	if lvl != 99 {
		t.Errorf("expected level cap at 99, got %d", lvl)
	}
	if into <= 0 {
		t.Errorf("expected XP to keep counting past level 99 threshold, got into=%d", into)
	}
}

func TestEstimateDaysToLevelETA(t *testing.T) {
	// Level 10 requires (9)^2 * 50 = 4050 XP
	if got := totalXPForLevel(10); got != 4050 {
		t.Fatalf("expected level 10 totalXP = 4050, got %d", got)
	}
	days := estimateDaysToLevel(10, 50, 100.0)
	if days == nil || *days != 40 {
		t.Errorf("expected 40 days ETA, got %v", days)
	}
	if estimateDaysToLevel(10, 50, 0) != nil {
		t.Errorf("expected nil ETA when avgXPPerDay == 0")
	}
	already := estimateDaysToLevel(10, 5000, 100.0)
	if already == nil || *already != 0 {
		t.Errorf("expected 0 days when already past target XP, got %v", already)
	}
}
