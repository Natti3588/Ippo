package domain

type LearningGoal struct {
	Id   string
	Slug string
	Name string
}

type MyProfile struct {
	Goals []LearningGoal
	Bio   string
}

// LearnerSummary はユーザー検索の一覧の1行を表す。
type LearnerSummary struct {
	Id          string
	DisplayName string
	Goals       []LearningGoal
	BioPreview  string
	Truncated   bool
}

// LearnerPage はユーザー検索の結果の1ページ分を表す。
type LearnerPage struct {
	Items      []LearnerSummary
	TotalPages int32
}

type LearnerProfile struct {
	Id            string
	DisplayName   string
	Goals         []LearningGoal
	Bio           string
	CurrentStreak int32
	TotalDays     int32
	Blocking      bool
}
