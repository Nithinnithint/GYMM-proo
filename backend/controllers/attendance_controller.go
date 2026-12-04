package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"gym-management-backend/config"
)

// GetAttendance returns attendance records with member names.
func GetAttendance(c *gin.Context) {
	query := `
		SELECT
			a.id,
			m.name AS member,
			a.check_in
		FROM attendance a
		INNER JOIN members m
			ON a.member_id = m.id
		ORDER BY a.check_in DESC
	`

	rows, err := config.DB.Query(context.Background(), query)
	if err != nil {
		log.Println("Get attendance error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to fetch attendance",
		})
		return
	}
	defer rows.Close()

	type AttendanceRecord struct {
		ID      int64     `json:"id"`
		Member  string    `json:"member"`
		CheckIn time.Time `json:"check_in"`
	}

	records := []AttendanceRecord{}

	for rows.Next() {
		var record AttendanceRecord

		err := rows.Scan(
			&record.ID,
			&record.Member,
			&record.CheckIn,
		)

		if err != nil {
			log.Println("Attendance scan error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Unable to read attendance",
			})
			return
		}

		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		log.Println("Attendance rows error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to read attendance",
		})
		return
	}

	c.JSON(http.StatusOK, records)
}

// CheckIn marks a member as present.
func CheckIn(c *gin.Context) {
	var request struct {
		MemberID int64 `json:"member_id" binding:"required,gt=0"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Please select a valid member",
		})
		return
	}

	var attendanceID int64
	var checkIn time.Time

	query := `
		INSERT INTO attendance (member_id)
		VALUES ($1)
		RETURNING id, check_in
	`

	err := config.DB.QueryRow(
		context.Background(),
		query,
		request.MemberID,
	).Scan(&attendanceID, &checkIn)

	if err != nil {
		log.Println("Check-in error:", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Unable to mark attendance. Check whether the member exists.",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":       "Attendance marked successfully!",
		"attendance_id": attendanceID,
		"member_id":     request.MemberID,
		"check_in":      checkIn,
	})
}
