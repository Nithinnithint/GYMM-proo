package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gym-management-backend/controllers"
	"gym-management-backend/middleware"
)

// SetupRoutes connects every URL to its controller function.
func SetupRoutes(r *gin.Engine) {
	// Open this in the browser to check that the server is running
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "GymPro API is running"})
	})

	api := r.Group("/api")

	// Public routes (no login needed)
	api.POST("/auth/register", controllers.Register)
	api.POST("/auth/login", controllers.Login)

	// Protected routes (login token required)
	protected := api.Group("")
	protected.Use(middleware.AuthRequired())
	{
		protected.GET("/dashboard", controllers.GetDashboard)

		protected.GET("/members", controllers.GetMembers)
		protected.POST("/members", controllers.CreateMember)
		protected.PUT("/members/:id", controllers.UpdateMember)
		protected.DELETE("/members/:id", controllers.DeleteMember)

		protected.GET("/plans", controllers.GetPlans)
		protected.POST("/plans", controllers.CreatePlan)
		protected.PUT("/plans/:id", controllers.UpdatePlan)
		protected.DELETE("/plans/:id", controllers.DeletePlan)

		protected.GET("/memberships", controllers.GetMemberships)
		protected.POST("/memberships", controllers.AssignMembership)
		protected.DELETE("/memberships/:id", controllers.DeleteMembership)

		protected.GET("/attendance", controllers.GetAttendance)
		protected.POST("/attendance/checkin", controllers.CheckIn)
	}
}
