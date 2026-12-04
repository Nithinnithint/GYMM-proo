package controllers

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"gym-management-backend/config"
)

// GetDashboard returns the numbers shown on the dashboard page.
// GET /api/dashboard
func GetDashboard(c *gin.Context) {
	var totalMembers, activeMembers, totalPlans, activeMemberships, expiringSoon, todayCheckins int64
	var totalRevenue float64

	err := config.DB.QueryRow(context.Background(),
		`SELECT
		    (SELECT COUNT(*) FROM members),
		    (SELECT COUNT(*) FROM members WHERE status = 'Active'),
		    (SELECT COUNT(*) FROM membership_plans),
		    (SELECT COUNT(*) FROM memberships WHERE status = 'Active' AND end_date >= CURRENT_DATE),
		    (SELECT COUNT(*) FROM memberships
		         WHERE status = 'Active' AND end_date BETWEEN CURRENT_DATE AND CURRENT_DATE + 7),
		    (SELECT COUNT(*) FROM attendance WHERE check_in::date = CURRENT_DATE),
		    (SELECT COALESCE(SUM(p.price), 0)::float8
		         FROM memberships ms JOIN membership_plans p ON p.id = ms.plan_id)`,
	).Scan(&totalMembers, &activeMembers, &totalPlans, &activeMemberships,
		&expiringSoon, &todayCheckins, &totalRevenue)
	if err != nil {
		log.Println("dashboard stats failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load dashboard"})
		return
	}

	// Members whose membership ends within the next 7 days
	rows, err := config.DB.Query(context.Background(),
		`SELECT m.id, m.name, p.name, to_char(ms.end_date, 'YYYY-MM-DD')
		 FROM memberships ms
		 JOIN members m ON m.id = ms.member_id
		 JOIN membership_plans p ON p.id = ms.plan_id
		 WHERE ms.status = 'Active' AND ms.end_date BETWEEN CURRENT_DATE AND CURRENT_DATE + 7
		 ORDER BY ms.end_date
		 LIMIT 10`)
	if err != nil {
		log.Println("dashboard expiring list failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load dashboard"})
		return
	}
	defer rows.Close()

	type expiring struct {
		MemberID   int64  `json:"member_id"`
		MemberName string `json:"member_name"`
		PlanName   string `json:"plan_name"`
		EndDate    string `json:"end_date"`
	}
	expiringMembers := []expiring{}
	for rows.Next() {
		var e expiring
		if err := rows.Scan(&e.MemberID, &e.MemberName, &e.PlanName, &e.EndDate); err != nil {
			log.Println("scan expiring failed:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load dashboard"})
			return
		}
		expiringMembers = append(expiringMembers, e)
	}
	if err := rows.Err(); err != nil {
		log.Println("dashboard expiring rows failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load dashboard"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total_members":      totalMembers,
		"active_members":     activeMembers,
		"total_plans":        totalPlans,
		"active_memberships": activeMemberships,
		"expiring_soon":      expiringSoon,
		"today_checkins":     todayCheckins,
		"total_revenue":      totalRevenue,
		"expiring_members":   expiringMembers,
	})
}
