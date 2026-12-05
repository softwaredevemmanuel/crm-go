package controllers

import (
	"errors"
	"net/http"
	"strconv"
	_ "crm-go/docs" // swagger docs (generated)
	"github.com/gin-gonic/gin"

	"crm-go/dto"
	"crm-go/services/beneficiary"
)

type BeneficiaryController struct {
	Service *services.BeneficiaryService
}

func NewBeneficiaryController(s *services.BeneficiaryService) *BeneficiaryController {
	return &BeneficiaryController{Service: s}
}

// CreateBeneficiary godoc
//
//	@Summary		Create a transfer beneficiary (Flutterwave)
//	@Tags			Beneficiariesm
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		dto.CreateBeneficiaryRequest	true	"Beneficiary payload"
//	@Success		201		{object}	dto.BeneficiarySingleResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		502		{object}	dto.ErrorResponse	"Upstream Flutterwave error"
//	@Security		BearerAuth
//	@Router			/api/beneficiaries [post]
func (ctrl *BeneficiaryController) Create(c *gin.Context) {
	var req dto.CreateBeneficiaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:  "validation failed",
			Fields: map[string]string{"body": err.Error()},
		})
		return
	}

	resp, err := ctrl.Service.Create(req)
	if err != nil {
		writeFlutterwaveError(c, err)
		return
	}
	c.JSON(http.StatusCreated, resp)
}

// ListBeneficiaries godoc
//
//	@Summary		List all beneficiaries (Flutterwave)
//	@Tags			Beneficiariesm
//	@Produce		json
//	@Param			page	query		int	false	"Page number"	default(1)
//	@Success		200		{object}	dto.BeneficiaryListResponse
//	@Security		BearerAuth
//	@Router			/api/beneficiaries [get]
func (ctrl *BeneficiaryController) List(c *gin.Context) {
	var q dto.ListBeneficiariesQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid query", Message: err.Error()})
		return
	}

	resp, err := ctrl.Service.List(q)
	if err != nil {
		writeFlutterwaveError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

// GetBeneficiarymee godoc
//
//	@Summary		Fetch a beneficiary by ID (Flutterwave)
//	@Tags			Beneficiariesmee
//	@Produce		json
//	@Param			id	path		int	true	"Beneficiary ID"
//	@Success		200	{object}	dto.BeneficiarySingleResponse
//	@Failure		404	{object}	dto.ErrorResponse
//	@Security		BearerAuth
//	@Router			/api/beneficiaries/{id} [get]
func (ctrl *BeneficiaryController) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid beneficiary id"})
		return
	}

	resp, err := ctrl.Service.GetByID(id)
	if err != nil {
		writeFlutterwaveError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

// DeleteBeneficiarymee godoc
//
//	@Summary		Delete a beneficiary (Flutterwave)
//	@Tags			Beneficiariesmee
//	@Produce		json
//	@Param			id	path		int	true	"Beneficiary ID"
//	@Success		200	{object}	dto.BeneficiaryDeleteResponse
//	@Failure		404	{object}	dto.ErrorResponse
//	@Security		BearerAuth
//	@Router			/api/beneficiaries/{id} [delete]
func (ctrl *BeneficiaryController) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid beneficiary id"})
		return
	}

	resp, err := ctrl.Service.Delete(id)
	if err != nil {
		writeFlutterwaveError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

// writeFlutterwaveError centralizes upstream-error mapping.
func writeFlutterwaveError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrBeneficiaryNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
	case errors.Is(err, services.ErrMissingSecretKey):
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
	case errors.Is(err, services.ErrFlutterwaveAPI):
		c.JSON(http.StatusBadGateway, dto.ErrorResponse{Error: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
	}
}