package routes

import (
	"crm-go/controllers/beneficiary"
	"crm-go/middleware"
	"crm-go/services/beneficiary"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func BeneficiaryRoutes(api *gin.RouterGroup, db *gorm.DB) {
	svc := services.NewBeneficiaryService()
	ctrl := controllers.NewBeneficiaryController(svc)

	group := api.Group("/api")
	group.Use(middleware.AuthMiddleware())
	{
		group.POST("/beneficiaries", ctrl.Create)
		group.GET("/beneficiaries", ctrl.List)
		group.GET("/beneficiaries/:id", ctrl.Get)
		group.DELETE("/beneficiaries/:id", ctrl.Delete)
	}
}