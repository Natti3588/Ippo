package domain

import "time"

type StudySummary struct {
	StudiedToday  bool
	CurrentStreak int32
	LongestStreak int32
	TotalDays     int32
}

type RankingEntry struct {
	UserID      string
	DisplayName string
	WeeklyDays  int32
	TotalDays   int32
	Rank        int32
}

type WeeklyRanking struct {
	WeekStart time.Time
	WeekEnd   time.Time
	Entries   []RankingEntry
}
