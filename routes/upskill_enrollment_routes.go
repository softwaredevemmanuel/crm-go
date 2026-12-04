package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"crm-go/controllers/upskill_enrollment"
	"crm-go/services/upskill_enrollment"
	"crm-go/middleware"
)

func UpskillEnrollmentRoutes(router *gin.RouterGroup, db *gorm.DB) {
	svc := services.NewUpskillEnrollmentService(db)
	ctrl := controllers.NewUpskillEnrollmentController(svc)

	enrollments := router.Group("/api")
	enrollments.Use(middleware.AuthMiddleware())
	{
		enrollments.POST("/upskill-enrollments", ctrl.CreateEnrollment)
		enrollments.POST("/upskill-enrollments/bulk", ctrl.BulkEnroll)
		enrollments.GET("/upskill-enrollments", ctrl.ListEnrollments)
		enrollments.GET("/upskill-enrollments/:id", ctrl.GetEnrollment)
		enrollments.PATCH("/upskill-enrollments/:id", ctrl.UpdateEnrollment)
		enrollments.PUT("/upskill-enrollments/:id", ctrl.UpdateEnrollment)
		enrollments.DELETE("/upskill-enrollments/:id", ctrl.DeleteEnrollment)
	}

	// Nested program enrollment endpoints
	programs := router.Group("/api")
	programs.Use(middleware.AuthMiddleware())
	{
		programs.GET("/upskill-programs-enrollment/:program_id/enrollments", ctrl.ListProgramEnrollments)
		programs.GET("/upskill-programs-enrollment/:program_id/enrollments/stats", ctrl.GetProgramEnrollmentStats)
	}
}