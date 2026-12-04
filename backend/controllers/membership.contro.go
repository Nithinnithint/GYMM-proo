package controllers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"gym-management-backend/config"
	"gym-management-backend/models"
)

const dateLayout = "2006-01-02"

// GetMemberships lists memberships with the member and plan names.
// GET /api/memberships            (all)
// GET /api/memberships?member_id=3 (only one member)
func GetMemberships(c *gin.Context) {
	memberID, _ := strconv.ParseInt(c.Query("member_id"), 10, 64) // 0 when not given

	rows, err := config.DB.Query(context.Background(),
		`SELECT ms.id, ms.member_id, m.name, ms.plan_id, p.name, p.price::float8,
		        to_char(ms.start_date, 'YYYY-MM-DD'),
		        to_char(ms.end_date, 'YYYY-MM-DD'),
		        CASE WHEN ms.end_date < CURRENT_DATE THEN 'Expired' ELSE COALESCE(ms.status, 'Active') END
		 FROM memberships ms
		 JOIN members m ON m.id = ms.member_id
		 JOIN membership_plans p ON p.id = ms.plan_id
		 WHERE ($1::bigint = 0 OR ms.member_id = $1)
		 ORDER BY ms.id DESC`, memberID)
	if err != nil {
		log.Println("get memberships failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load memberships"})
		return
	}
	defer rows.Close()

	list := []models.Membership{}
	for rows.Next() {
		var ms models.Membership
		if err := rows.Scan(&ms.ID, &ms.MemberID, &ms.MemberName, &ms.PlanID, &ms.PlanName,
			&ms.Price, &ms.StartDate, &ms.EndDate, &ms.Status); err != nil {
			log.Println("scan membership failed:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read memberships"})
			return
		}
		list = append(list, ms)
	}
	if err := rows.Err(); err != nil {
		log.Println("memberships rows failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load memberships"})
		return
	}

	c.JSON(http.StatusOK, list)
}

// AssignMembership gives a plan to a member. The end date is calculated
// automatically: start date + plan duration.  POST /api/memberships
func AssignMembership(c *gin.Context) {
	var input models.MembershipInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "member_id and plan_id are required"})
		return
	}

	start := time.Now()
	if input.StartDate != "" {
		parsed, err := time.Parse(dateLayout, input.StartDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "start_date must look like 2026-11-07"})
			return
		}
		start = parsed
	}

	var duration int
	err := config.DB.QueryRow(context.Background(),
		`SELECT duration_days FROM membership_plans WHERE id = $1`, input.PlanID).Scan(&duration)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "plan not found"})
			return
		}
		log.Println("find plan failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not assign membership"})
		return
	}

	end := start.AddDate(0, 0, duration)

	var id int64
	err = config.DB.QueryRow(context.Background(),
		`INSERT INTO memberships (member_id, plan_id, start_date, end_date)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		input.MemberID, input.PlanID, start, end).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" { // member does not exist
			c.JSON(http.StatusNotFound, gin.H{"error": "member not found"})
			return
		}
		log.Println("assign membership failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not assign membership"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "membership assigned",
		"id":         id,
		"start_date": start.Format(dateLayout),
		"end_date":   end.Format(dateLayout),
	})
}

// DeleteMembership removes a membership.  DELETE /api/memberships/:id
func DeleteMembership(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	result, err := config.DB.Exec(context.Background(), `DELETE FROM memberships WHERE id = $1`, id)
	if err != nil {
		log.Println("delete membership failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete membership"})
		return
	}
	if result.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "membership not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "membership deleted"})
}
