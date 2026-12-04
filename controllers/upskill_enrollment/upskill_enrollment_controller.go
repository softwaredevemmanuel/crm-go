package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"crm-go/dto"
	"crm-go/services/upskill_enrollment"
)

type UpskillEnrollmentController struct {
	Service *services.UpskillEnrollmentService
}

func NewUpskillEnrollmentController(service *services.UpskillEnrollmentService) *UpskillEnrollmentController {
	return &UpskillEnrollmentController{Service: service}
}

// CreateEnrollment godoc
//
//	@Summary		Enroll a user in a program
//	@Tags			Upskill Enrollments
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		dto.CreateEnrollmentRequest	true	"Enrollment payload"
//	@Success		201		{object}	dto.SingleEnrollmentResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		404		{object}	dto.ErrorResponse	"User or program not found"
//	@Failure		409		{object}	dto.ErrorResponse	"Already enrolled"
//	@Security		BearerAuth
//	@Router			/api/upskill-enrollments [post]
func (ctrl *UpskillEnrollmentController) CreateEnrollment(c *gin.Context) {
	var req dto.CreateEnrollmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:  "validation failed",
			Fields: map[string]string{"body": err.Error()},
		})
		return
	}

	e, err := ctrl.Service.Create(req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrUserNotFound), errors.Is(err, services.ErrProgramNotFound):
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, services.ErrAlreadyEnrolled):
			c.JSON(http.StatusConflict, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, services.ErrProgramInactive):
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, dto.SingleEnrollmentResponse{
		Data: dto.FromEnrollmentModel(e, true),
	})
}

// BulkEnroll godoc
//
//	@Summary		Enroll multiple users in a program
//	@Tags			Upskill Enrollments
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		dto.BulkEnrollRequest	true	"Bulk enroll payload"
//	@Success		200		{object}	dto.BulkEnrollResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		404		{object}	dto.ErrorResponse	"Program not found"
//	@Security		BearerAuth
//	@Router			/api/upskill-enrollments/bulk [post]
func (ctrl *UpskillEnrollmentController) BulkEnroll(c *gin.Context) {
	var req dto.BulkEnrollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:  "validation failed",
			Fields: map[string]string{"body": err.Error()},
		})
		return
	}

	resp, err := ctrl.Service.BulkEnroll(req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrProgramNotFound):
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, services.ErrProgramInactive):
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ListEnrollments godoc
//
//	@Summary		List enrollments (paginated)
//	@Tags			Upskill Enrollments
//	@Produce		json
//	@Param			page		query		int		false	"Page number"
//	@Param			limit		query		int		false	"Items per page"
//	@Param			search		query		string	false	"Search by user name or email"
//	@Param			status		query		string	false	"Filter by status"
//	@Param			program_id	query		string	false	"Filter by program UUID"
//	@Param			user_id		query		string	false	"Filter by user UUID"
//	@Success		200			{object}	dto.PaginatedEnrollmentsResponse
//	@Security		BearerAuth
//	@Router			/api/upskill-enrollments [get]
func (ctrl *UpskillEnrollmentController) ListEnrollments(c *gin.Context) {
	var q dto.ListEnrollmentsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid query", Message: err.Error()})
		return
	}

	enrollments, total, err := ctrl.Service.List(q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	items := make([]dto.EnrollmentResponse, 0, len(enrollments))
	for i := range enrollments {
		items = append(items, dto.FromEnrollmentModel(&enrollments[i], true))
	}
	totalPages := int((total + int64(q.Limit) - 1) / int64(q.Limit))

	c.JSON(http.StatusOK, dto.PaginatedEnrollmentsResponse{
		Data:       items,
		Total:      total,
		Page:       q.Page,
		Limit:      q.Limit,
		TotalPages: totalPages,
	})
}

// ListProgramEnrollments godoc
//
//	@Summary		List enrollments for a specific program
//	@Tags			Upskill Enrollments
//	@Produce		json
//	@Param			program_id	path		string	true	"Program UUID"
//	@Success		200			{object}	dto.PaginatedEnrollmentsResponse
//	@Security		BearerAuth
//	@Router			/api/upskill-programs-enrollment/{program_id}/enrollments [get]
func (ctrl *UpskillEnrollmentController) ListProgramEnrollments(c *gin.Context) {
	programID, err := uuid.Parse(c.Param("program_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid program id"})
		return
	}

	var q dto.ListEnrollmentsQuery
	_ = c.ShouldBindQuery(&q)
	if q.Page == 0 {
		q.Page = 1
	}
	if q.Limit == 0 {
		q.Limit = 20
	}
	if q.SortBy == "" {
		q.SortBy = "enrolled_at"
	}
	if q.SortOrder == "" {
		q.SortOrder = "desc"
	}

	enrollments, total, err := ctrl.Service.ListByProgram(programID, q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	items := make([]dto.EnrollmentResponse, 0, len(enrollments))
	for i := range enrollments {
		items = append(items, dto.FromEnrollmentModel(&enrollments[i], true))
	}
	totalPages := int((total + int64(q.Limit) - 1) / int64(q.Limit))

	c.JSON(http.StatusOK, dto.PaginatedEnrollmentsResponse{
		Data:       items,
		Total:      total,
		Page:       q.Page,
		Limit:      q.Limit,
		TotalPages: totalPages,
	})
}

// GetEnrollment godoc
//
//	@Summary		Get an enrollment by ID
//	@Tags			Upskill Enrollments
//	@Produce		json
//	@Param			id	path		string	true	"Enrollment UUID"
//	@Success		200	{object}	dto.SingleEnrollmentResponse
//	@Failure		404	{object}	dto.ErrorResponse
//	@Security		BearerAuth
//	@Router			/api/upskill-enrollments/{id} [get]
func (ctrl *UpskillEnrollmentController) GetEnrollment(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid enrollment id"})
		return
	}
	e, err := ctrl.Service.GetByID(id)
	if err != nil {
		if errors.Is(err, services.ErrEnrollmentNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.SingleEnrollmentResponse{
		Data: dto.FromEnrollmentModel(e, true),
	})
}

// UpdateEnrollment godoc
//
//	@Summary		Update enrollment status
//	@Tags			Upskill Enrollments
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Enrollment UUID"
//	@Param			payload	body		dto.UpdateEnrollmentRequest	true	"Fields to update"
//	@Success		200		{object}	dto.SingleEnrollmentResponse
//	@Security		BearerAuth
//	@Router			/api/upskill-enrollments/{id} [patch]
func (ctrl *UpskillEnrollmentController) UpdateEnrollment(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid enrollment id"})
		return
	}
	var req dto.UpdateEnrollmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "validation failed", Message: err.Error()})
		return
	}
	e, err := ctrl.Service.Update(id, req)
	if err != nil {
		if errors.Is(err, services.ErrEnrollmentNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.SingleEnrollmentResponse{
		Data: dto.FromEnrollmentModel(e, true),
	})
}

// DeleteEnrollment godoc
//
//	@Summary		Unenroll (delete enrollment)
//	@Tags			Upskill Enrollments
//	@Produce		json
//	@Param			id	path	string	true	"Enrollment UUID"
//	@Success		204
//	@Failure		404	{object}	dto.ErrorResponse
//	@Security		BearerAuth
//	@Router			/api/upskill-enrollments/{id} [delete]
func (ctrl *UpskillEnrollmentController) DeleteEnrollment(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid enrollment id"})
		return
	}
	if err := ctrl.Service.Delete(id); err != nil {
		if errors.Is(err, services.ErrEnrollmentNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// GetProgramEnrollmentStats godoc
//
//	@Summary		Get enrollment stats for a program
//	@Tags			Upskill Enrollments
//	@Produce		json
//	@Param			program_id	path		string	true	"Program UUID"
//	@Success		200			{object}	dto.EnrollmentStatsResponse
//	@Security		BearerAuth
//	@Router			/api/upskill-programs-enrollment/{program_id}/enrollments/stats [get]
func (ctrl *UpskillEnrollmentController) GetProgramEnrollmentStats(c *gin.Context) {
	programID, err := uuid.Parse(c.Param("program_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid program id"})
		return
	}
	stats, err := ctrl.Service.StatsForProgram(programID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}