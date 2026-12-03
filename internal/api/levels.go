package api

import (
	"math"
	"net/http"
	"time"
)

type AscensionTier struct {
	From        int    `json:"from"`
	To          int    `json:"to"`
	Rank        string `json:"rank"`
	Name        string `json:"name"`
	Color       string `json:"color"`
	RewardTitle string `json:"reward_title"`
}

type AscensionLevelNode struct {
	Level       int    `json:"level"`
	TotalXP     int    `json:"total_xp"`
	Rank        string `json:"rank"`
	TierName    string `json:"tier_name"`
	Color       string `json:"color"`
	RewardTitle string `json:"reward_title"`
}

var ascensionTiers = []AscensionTier{
	{From: 1, To: 9, Rank: "E", Name: "Awakening", Color: "#22D3EE", RewardTitle: "Awakened"},
	{From: 10, To: 19, Rank: "D", Name: "Initiate", Color: "#34D399", RewardTitle: "E-Rank Initiate"},
	{From: 20, To: 29, Rank: "C", Name: "Vanguard", Color: "#60A5FA", RewardTitle: "Vanguard"},
	{From: 30, To: 39, Rank: "B", Name: "Elite", Color: "#A78BFA", RewardTitle: "Elite"},
	{From: 40, To: 49, Rank: "A", Name: "Champion", Color: "#F472B6", RewardTitle: "Champion"},
	{From: 50, To: 59, Rank: "S", Name: "Paragon", Color: "#FBBF24", RewardTitle: "Paragon"},
	{From: 60, To: 69, Rank: "SS", Name: "Titan", Color: "#FB923C", RewardTitle: "Titan"},
	{From: 70, To: 79, Rank: "SSS", Name: "Legend", Color: "#F87171", RewardTitle: "Legend"},
	{From: 80, To: 89, Rank: "Apex", Name: "Apex", Color: "#C084FC", RewardTitle: "Apex"},
	{From: 90, To: 98, Rank: "Mythic", Name: "Mythic", Color: "#38BDF8", RewardTitle: "Mythic"},
	{From: 99, To: 99, Rank: "Ascended", Name: "Ascended", Color: "#FDE047", RewardTitle: "Ascended"},
}

func tierForLevel(level int) AscensionTier {
	if level < 1 {
		return ascensionTiers[0]
	}
	if level >= 99 {
		return ascensionTiers[len(ascensionTiers)-1]
	}
	for _, t := range ascensionTiers {
		if level >= t.From && level <= t.To {
			return t
		}
	}
	return ascensionTiers[0]
}

func totalXPForLevel(level int) int {
	if level <= 1 {
		return 0
	}
	if level > 99 {
		level = 99
	}
	return (level - 1) * (level - 1) * 50
}

func estimateDaysToLevel(targetLevel, currentXP int, avgXPPerDay float64) *int {
	if avgXPPerDay <= 0 {
		return nil
	}
	targetXP := totalXPForLevel(targetLevel)
	if currentXP >= targetXP {
		zero := 0
		return &zero
	}
	days := int(math.Ceil(float64(targetXP-currentXP) / avgXPPerDay))
	return &days
}

func buildAscensionLevels() []AscensionLevelNode {
	nodes := make([]AscensionLevelNode, 0, 99)
	for lvl := 1; lvl <= 99; lvl++ {
		t := tierForLevel(lvl)
		nodes = append(nodes, AscensionLevelNode{
			Level:       lvl,
			TotalXP:     totalXPForLevel(lvl),
			Rank:        t.Rank,
			TierName:    t.Name,
			Color:       t.Color,
			RewardTitle: t.RewardTitle,
		})
	}
	return nodes
}

func (s *Server) handleGetLevels(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var xp int
	if err := s.pool.QueryRow(r.Context(), `SELECT xp FROM users WHERE id = $1`, userID).Scan(&xp); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load user xp")
		return
	}

	since28d := time.Now().UTC().AddDate(0, 0, -28)
	var total28d int
	_ = s.pool.QueryRow(r.Context(),
		`SELECT COALESCE(SUM(amount), 0) FROM xp_events WHERE user_id = $1 AND created_at >= $2`,
		userID, since28d).Scan(&total28d)

	avgPerDay := float64(total28d) / 28.0
	level, xpInto, xpForNext := levelFromXP(xp)
	currentTier := tierForLevel(level)

	writeJSON(w, http.StatusOK, map[string]any{
		"current_xp":          xp,
		"current_level":       level,
		"current_rank":        currentTier.Rank,
		"current_tier_name":   currentTier.Name,
		"xp_into_level":       xpInto,
		"xp_for_next_level":   xpForNext,
		"avg_xp_per_day_28d":  math.Round(avgPerDay*100) / 100,
		"tiers":               ascensionTiers,
		"levels":              buildAscensionLevels(),
	})
}
