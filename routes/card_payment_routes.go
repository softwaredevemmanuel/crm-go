package routes

import (
	"crm-go/controllers/card_payment"
	"crm-go/middleware"
	"crm-go/services/card_payment"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CardPaymentRoutes(api *gin.RouterGroup, db *gorm.DB) {
	svc := services.NewCardPaymentService()
	ctrl := controllers.NewCardPaymentController(svc)

	group := api.Group("/api/payments")
	group.Use(middleware.AuthMiddleware())
	{
		group.POST("/card/charge", ctrl.InitiateCardCharge)
		group.POST("/card/validate", ctrl.ValidateCardOTP)
		group.GET("/transactions/:id/verify", ctrl.VerifyTransaction)
	}
}