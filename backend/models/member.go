package models

// Member matches the "members" table.
// Phone is a number (BIGINT in the database). 0 means "not given".
type Member struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    int64  `json:"phone"`
	Gender   string `json:"gender"`
	JoinDate string `json:"join_date"` // format: 2026-11-07
	Status   string `json:"status"`
}

// MemberInput is used when adding or updating a member.
type MemberInput struct {
	Name   string `json:"name" binding:"required"`
	Email  string `json:"email"`
	Phone  int64  `json:"phone"`
	Gender string `json:"gender"`
	Status string `json:"status"`
}
