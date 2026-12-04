package models

import "time"

// Attendance matches the "attendance" table (plus the member name).
type Attendance struct {
	ID         int64     `json:"id"`
	MemberID   int64     `json:"member_id"`
	MemberName string    `json:"member_name"`
	CheckIn    time.Time `json:"check_in"`
}

// CheckInInput is used when a member checks in at the gym.
type CheckInInput struct {
	MemberID int64 `json:"member_id" binding:"required"`
}
