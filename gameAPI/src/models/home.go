package models

type UserPointsResponse struct {
	TotalPoints int `json:"totalPoints"`
	Rank        int `json:"rank"`
}

type HomeOverviewResponse struct {
	Stats       *ActiveUserStats `json:"stats"`
	Leaderboard []UserSummary    `json:"leaderboard"`
	Pagination  *PaginationInfo  `json:"pagination"`
}

type ActiveUserStats struct {
	DailyActiveUsers   int `json:"dailyActiveUsers" bson:"daily_active_users"`
	MonthlyActiveUsers int `json:"monthlyActiveUsers" bson:"monthly_active_users"`
}

type PaginationInfo struct {
	CurrentPage int  `json:"currentPage"`
	PageSize    int  `json:"pageSize"`
	HasMore     bool `json:"hasMore"`
}
