package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"crm-go/dto"
	"crm-go/services/card_payment"
)

type CardPaymentController struct {
	Service *services.CardPaymentService
}

func NewCardPaymentController(s *services.CardPaymentService) *CardPaymentController {
	return &CardPaymentController{Service: s}
}

// InitiateCardCharge godoc
//
//	@Summary		Initiate a card charge (step 1)
//	@Description	Send card details to Flutterwave. Response indicates next action: pin, otp, redirect, or verify.
//	@Tags			Card Payments
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		dto.InitiateCardChargeRequest	true	"Card charge payload"
//	@Success		200		{object}	dto.CardPaymentActionResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		502		{object}	dto.ErrorResponse	"Flutterwave error"
//	@Security		BearerAuth
//	@Router			/api/payments/card/charge [post]
func (ctrl *CardPaymentController) InitiateCardCharge(c *gin.Context) {
	var req dto.InitiateCardChargeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:  "validation failed",
			Fields: map[string]string{"body": err.Error()},
		})
		return
	}

	resp, err := ctrl.Service.InitiateCharge(req)
	if err != nil {
		writeCardPaymentError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

// ValidateCardOTP godoc
//
//	@Summary		Validate a card charge with OTP (step 2, if required)
//	@Tags			Card Payments
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		dto.ValidateCardOTPRequest	true	"OTP validation payload"
//	@Success		200		{object}	dto.CardPaymentActionResponse
//	@Security		BearerAuth
//	@Router			/api/payments/card/validate [post]
func (ctrl *CardPaymentController) ValidateCardOTP(c *gin.Context) {
	var req dto.ValidateCardOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:  "validation failed",
			Fields: map[string]string{"body": err.Error()},
		})
		return
	}

	resp, err := ctrl.Service.ValidateCharge(req)
	if err != nil {
		writeCardPaymentError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

// VerifyTransaction godoc
//
//	@Summary		Verify a transaction (final failsafe)
//	@Description	Always call this before giving value. Checks status, amount, and currency.
//	@Tags			Card Payments
//	@Produce		json
//	@Param			id	path		int	true	"Flutterwave transaction ID"
//	@Success		200	{object}	dto.FlutterwaveVerifyResponse
//	@Security		BearerAuth
//	@Router			/api/payments/transactions/{id}/verify [get]
func (ctrl *CardPaymentController) VerifyTransaction(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid transaction id"})
		return
	}

	resp, err := ctrl.Service.VerifyTransaction(id)
	if err != nil {
		writeCardPaymentError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func writeCardPaymentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrMissingSecretKey):
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
	case errors.Is(err, services.ErrFlutterwaveAPI):
		c.JSON(http.StatusBadGateway, dto.ErrorResponse{Error: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
	}
}