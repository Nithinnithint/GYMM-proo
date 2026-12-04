package controllers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"gym-management-backend/config"
	"gym-management-backend/models"
)

// memberColumns is the list of columns we read for every member.
// COALESCE turns empty (NULL) database values into "" or 0.
const memberColumns = `id, name, COALESCE(email, ''), COALESCE(phone, 0),
	COALESCE(gender, ''), to_char(join_date, 'YYYY-MM-DD'), COALESCE(status, '')`

func scanMember(row pgx.Row) (models.Member, error) {
	var m models.Member
	err := row.Scan(&m.ID, &m.Name, &m.Email, &m.Phone, &m.Gender, &m.JoinDate, &m.Status)
	return m, err
}

// parseID reads the :id value from the URL, for example /api/members/5
func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return 0, false
	}
	return id, true
}

// validPhone: phone is optional (0), otherwise it must have 10 to 15 digits.
func validPhone(phone int64) bool {
	return phone == 0 || (phone >= 1000000000 && phone <= 999999999999999)
}

// GetMembers lists all members.  GET /api/members?search=raj
func GetMembers(c *gin.Context) {
	search := strings.TrimSpace(c.Query("search"))

	rows, err := config.DB.Query(context.Background(),
		`SELECT `+memberColumns+`
		 FROM members
		 WHERE ($1 = ''
		        OR name ILIKE '%' || $1 || '%'
		        OR COALESCE(email, '') ILIKE '%' || $1 || '%'
		        OR COALESCE(phone::text, '') LIKE '%' || $1 || '%')
		 ORDER BY id DESC`, search)
	if err != nil {
		log.Println("get members failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load members"})
		return
	}
	defer rows.Close()

	members := []models.Member{}
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			log.Println("scan member failed:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read members"})
			return
		}
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		log.Println("members rows failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load members"})
		return
	}

	c.JSON(http.StatusOK, members)
}

// CreateMember adds a new member.  POST /api/members
func CreateMember(c *gin.Context) {
	var input models.MemberInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "member name is required"})
		return
	}
	if !validPhone(input.Phone) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "phone must be a number with 10 to 15 digits"})
		return
	}
	if strings.TrimSpace(input.Status) == "" {
		input.Status = "Active"
	}

	member, err := scanMember(config.DB.QueryRow(context.Background(),
		`INSERT INTO members (name, email, phone, gender, status)
		 VALUES ($1, NULLIF($2, ''), NULLIF($3::bigint, 0), NULLIF($4, ''), $5)
		 RETURNING `+memberColumns,
		strings.TrimSpace(input.Name), strings.TrimSpace(input.Email), input.Phone, strings.TrimSpace(input.Gender), input.Status))
	if err != nil {
		log.Println("create member failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not add member"})
		return
	}

	c.JSON(http.StatusCreated, member)
}

// UpdateMember changes a member.  PUT /api/members/:id
func UpdateMember(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var input models.MemberInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "member name is required"})
		return
	}
	if !validPhone(input.Phone) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "phone must be a number with 10 to 15 digits"})
		return
	}

	member, err := scanMember(config.DB.QueryRow(context.Background(),
		`UPDATE members
		 SET name = $1,
		     email = NULLIF($2, ''),
		     phone = NULLIF($3::bigint, 0),
		     gender = NULLIF($4, ''),
		     status = COALESCE(NULLIF($5, ''), status)
		 WHERE id = $6
		 RETURNING `+memberColumns,
		strings.TrimSpace(input.Name), strings.TrimSpace(input.Email), input.Phone,
		strings.TrimSpace(input.Gender), strings.TrimSpace(input.Status), id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "member not found"})
			return
		}
		log.Println("update member failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update member"})
		return
	}

	c.JSON(http.StatusOK, member)
}

// DeleteMember removes a member (and their memberships and attendance).
// DELETE /api/members/:id
func DeleteMember(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	result, err := config.DB.Exec(context.Background(), `DELETE FROM members WHERE id = $1`, id)
	if err != nil {
		log.Println("delete member failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete member"})
		return
	}
	if result.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "member not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "member deleted"})
}
