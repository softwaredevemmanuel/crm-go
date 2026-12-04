package dto

import (
	"time"

	"github.com/google/uuid"

	"crm-go/models"
)

// ============================================================
// Create / Update
// ============================================================
type CreateEnrollmentRequest struct {
	UserID    uuid.UUID `json:"user_id" binding:"required"`
	ProgramID uuid.UUID `json:"program_id" binding:"required"`
	Status    string    `json:"status" binding:"omitempty,oneof=enrolled in_progress completed dropped suspended"`
}

type UpdateEnrollmentRequest struct {
	Status *string `json:"status" binding:"omitempty,oneof=enrolled in_progress completed dropped suspended"`
}

type BulkEnrollRequest struct {
	ProgramID uuid.UUID   `json:"program_id" binding:"required"`
	UserIDs   []uuid.UUID `json:"user_ids" binding:"required,min=1,dive"`
}

// ============================================================
// Responses
// ============================================================
type EnrollmentUserMini struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
}

type EnrollmentProgramMini struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

type EnrollmentResponse struct {
	ID         uuid.UUID              `json:"id"`
	UserID     uuid.UUID              `json:"user_id"`
	ProgramID  uuid.UUID              `json:"program_id"`
	Status     string                 `json:"status"`
	EnrolledAt time.Time              `json:"enrolled_at"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`

	// Embedded relations (only when preloaded)
	User    *EnrollmentUserMini    `json:"user,omitempty"`
	Program *EnrollmentProgramMini `json:"program,omitempty"`
}

func FromEnrollmentModel(e *models.UpskillEnrollment, includeRelations bool) EnrollmentResponse {
	resp := EnrollmentResponse{
		ID:         e.ID,
		UserID:     e.UserID,
		ProgramID:  e.ProgramID,
		Status:     string(e.Status),
		EnrolledAt: e.EnrolledAt,
		CreatedAt:  e.CreatedAt,
		UpdatedAt:  e.UpdatedAt,
	}

	if includeRelations {
		if e.User.ID != uuid.Nil {
			resp.User = &EnrollmentUserMini{
				ID:        e.User.ID,
				FirstName: e.User.FirstName,
				LastName:  e.User.LastName,
				Email:     e.User.Email,
			}
		}
		if e.Program.ID != uuid.Nil {
			resp.Program = &EnrollmentProgramMini{
				ID:   e.Program.ID,
				Name: e.Program.Name,
				Slug: e.Program.Slug,
			}
		}
	}

	return resp
}

// ============================================================
// List / envelopes
// ============================================================
type ListEnrollmentsQuery struct {
	Page      int    `form:"page,default=1" binding:"min=1"`
	Limit     int    `form:"limit,default=20" binding:"min=1,max=100"`
	Search    string `form:"search"`       // search by user name/email
	Status    string `form:"status"`
	ProgramID string `form:"program_id"`
	UserID    string `form:"user_id"`
	SortBy    string `form:"sort_by,default=enrolled_at"`
	SortOrder string `form:"sort_order,default=desc"`
}

type SingleEnrollmentResponse struct {
	Data EnrollmentResponse `json:"data"`
}

type PaginatedEnrollmentsResponse struct {
	Data       []EnrollmentResponse `json:"data"`
	Total      int64                `json:"total"`
	Page       int                  `json:"page"`
	Limit      int                  `json:"limit"`
	TotalPages int                  `json:"total_pages"`
}

type EnrollmentStatsResponse struct {
	ProgramID    uuid.UUID `json:"program_id"`
	Total        int64     `json:"total"`
	Enrolled     int64     `json:"enrolled"`
	InProgress   int64     `json:"in_progress"`
	Completed    int64     `json:"completed"`
	Dropped      int64     `json:"dropped"`
	Suspended    int64     `json:"suspended"`
}

type BulkEnrollResponse struct {
	Message  string   `json:"message" example:"Enrolled 5 users."`
	Enrolled int      `json:"enrolled"`
	Skipped  int      `json:"skipped"`
	SkippedIDs []uuid.UUID `json:"skipped_ids,omitempty"`
}

