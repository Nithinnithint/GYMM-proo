package controllers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"gym-management-backend/config"
	"gym-management-backend/models"
)

const planColumns = `id, name, duration_days, price::float8`

func scanPlan(row pgx.Row) (models.MembershipPlan, error) {
	var p models.MembershipPlan
	err := row.Scan(&p.ID, &p.Name, &p.DurationDays, &p.Price)
	return p, err
}

// GetPlans lists all membership plans.  GET /api/plans
func GetPlans(c *gin.Context) {
	rows, err := config.DB.Query(context.Background(),
		`SELECT `+planColumns+` FROM membership_plans ORDER BY duration_days, id`)
	if err != nil {
		log.Println("get plans failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load plans"})
		return
	}
	defer rows.Close()

	plans := []models.MembershipPlan{}
	for rows.Next() {
		p, err := scanPlan(rows)
		if err != nil {
			log.Println("scan plan failed:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read plans"})
			return
		}
		plans = append(plans, p)
	}
	if err := rows.Err(); err != nil {
		log.Println("plans rows failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load plans"})
		return
	}

	c.JSON(http.StatusOK, plans)
}

// CreatePlan adds a plan, for example Monthly / 30 days / 1500.  POST /api/plans
func CreatePlan(c *gin.Context) {
	var input models.PlanInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "plan name, duration_days (more than 0) and price are required"})
		return
	}

	plan, err := scanPlan(config.DB.QueryRow(context.Background(),
		`INSERT INTO membership_plans (name, duration_days, price)
		 VALUES ($1, $2, $3::float8)
		 RETURNING `+planColumns,
		strings.TrimSpace(input.Name), input.DurationDays, input.Price))
	if err != nil {
		log.Println("create plan failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not add plan"})
		return
	}

	c.JSON(http.StatusCreated, plan)
}

// UpdatePlan changes a plan.  PUT /api/plans/:id
func UpdatePlan(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var input models.PlanInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "plan name, duration_days (more than 0) and price are required"})
		return
	}

	plan, err := scanPlan(config.DB.QueryRow(context.Background(),
		`UPDATE membership_plans
		 SET name = $1, duration_days = $2, price = $3::float8
		 WHERE id = $4
		 RETURNING `+planColumns,
		strings.TrimSpace(input.Name), input.DurationDays, input.Price, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "plan not found"})
			return
		}
		log.Println("update plan failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update plan"})
		return
	}

	c.JSON(http.StatusOK, plan)
}

// DeletePlan removes a plan that nobody is using.  DELETE /api/plans/:id
func DeletePlan(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	result, err := config.DB.Exec(context.Background(), `DELETE FROM membership_plans WHERE id = $1`, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" { // plan is used by memberships
			c.JSON(http.StatusConflict, gin.H{"error": "this plan is used by existing memberships and cannot be deleted"})
			return
		}
		log.Println("delete plan failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete plan"})
		return
	}
	if result.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "plan not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "plan deleted"})
}
