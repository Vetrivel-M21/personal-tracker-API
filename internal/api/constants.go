package api

const (
	// DailyQuestXPCap caps total XP earned from daily quests in a single user-local day.
	DailyQuestXPCap = 500

	// MinQuestSets is the minimum number of ticked workout sets required for full quest XP.
	MinQuestSets = 3

	// MinSecondsPerSet is the minimum plausible elapsed seconds per set before flagging suspicious.
	MinSecondsPerSet = 8

	// SuspiciousXPRatio is the reduced XP multiplier awarded when a quest completion is flagged suspicious.
	SuspiciousXPRatio = 0.25
)
