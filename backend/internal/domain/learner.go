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
