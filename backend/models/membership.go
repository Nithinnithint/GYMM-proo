package models

// Membership matches the "memberships" table (plus the member and plan names).
type Membership struct {
	ID         int64   `json:"id"`
	MemberID   int64   `json:"member_id"`
	MemberName string  `json:"member_name"`
	PlanID     int64   `json:"plan_id"`
	PlanName   string  `json:"plan_name"`
	Price      float64 `json:"price"`
	StartDate  string  `json:"start_date"` // format: 2026-11-07
	EndDate    string  `json:"end_date"`
	Status     string  `json:"status"` // Active or Expired
}

// MembershipInput is used when assigning a plan to a member.
// start_date is optional (format 2026-11-07). If empty, today is used.
type MembershipInput struct {
	MemberID  int64  `json:"member_id" binding:"required"`
	PlanID    int64  `json:"plan_id" binding:"required"`
	StartDate string `json:"start_date"`
}
