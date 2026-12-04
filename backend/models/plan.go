package models

// MembershipPlan matches the "membership_plans" table.
type MembershipPlan struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	DurationDays int     `json:"duration_days"`
	Price        float64 `json:"price"`
}

// PlanInput is used when adding or updating a plan.
type PlanInput struct {
	Name         string  `json:"name" binding:"required"`
	DurationDays int     `json:"duration_days" binding:"required,gt=0"`
	Price        float64 `json:"price" binding:"gte=0"`
}
