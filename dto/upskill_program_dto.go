package dto

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"

	"crm-go/models"
)

// ============================================================
// Program Course (pivot)
// ============================================================
type ProgramCourseInput struct {
	CourseID    uuid.UUID `json:"course_id" binding:"required"`
	CourseOrder int       `json:"course_order" binding:"omitempty,gte=1"`
	IsRequired  bool      `json:"is_required"`
}

type ProgramCourseResponse struct {
	ID          uuid.UUID           `json:"id"`
	CourseID    uuid.UUID           `json:"course_id"`
	CourseOrder int                 `json:"course_order"`
	IsRequired  bool                `json:"is_required"`
	Course      *CourseMiniResponse `json:"course,omitempty"`
}

type CourseMiniResponse struct {
	ID           uuid.UUID `json:"id"`
	Title        string    `json:"title"`
	Code         string    `json:"code"`
	Slug         string    `json:"slug"`
	ThumbnailURL string    `json:"thumbnail_url,omitempty"`
	Level        string    `json:"level,omitempty"`
}

// ============================================================
// Create / Update
// ============================================================
type CreateUpskillProgramRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=150"`
	Slug        string `json:"slug" binding:"omitempty,max=150"`
	Description string `json:"description" binding:"max=5000"`
	IsActive    *bool  `json:"is_active"`

	// Pricing & discount
	PriceCents      int64   `json:"price_cents" binding:"gte=0"`
	DiscountCents   int64   `json:"discount_cents" binding:"gte=0"`
	DiscountPercent float64 `json:"discount_percent" binding:"gte=0,lte=100"`

	// Media
	Image         string `json:"image" binding:"omitempty,url"`
	ThumbnailURL  string `json:"thumbnail_url" binding:"omitempty,url"`
	CoverImageURL string `json:"cover_image_url" binding:"omitempty,url"`
	VideoURL      string `json:"video_url" binding:"omitempty,url"`
	IntroVideoURL string `json:"intro_video_url" binding:"omitempty,url"`

	// Classification
	Level string `json:"level" binding:"omitempty,oneof=beginner intermediate advanced"`

	// Content
	LearningOutcomes []string `json:"learning_outcomes"`
	Requirements     []string `json:"requirements"`

	// Courses
	Courses []ProgramCourseInput `json:"courses" binding:"omitempty,dive"`
}

type UpdateUpskillProgramRequest struct {
	Name        *string `json:"name" binding:"omitempty,min=2,max=150"`
	Slug        *string `json:"slug" binding:"omitempty,max=150"`
	Description *string `json:"description" binding:"omitempty,max=5000"`
	IsActive    *bool   `json:"is_active"`

	PriceCents      *int64   `json:"price_cents" binding:"omitempty,gte=0"`
	DiscountCents   *int64   `json:"discount_cents" binding:"omitempty,gte=0"`
	DiscountPercent *float64 `json:"discount_percent" binding:"omitempty,gte=0,lte=100"`

	Image         *string `json:"image" binding:"omitempty,url"`
	ThumbnailURL  *string `json:"thumbnail_url" binding:"omitempty,url"`
	CoverImageURL *string `json:"cover_image_url" binding:"omitempty,url"`
	VideoURL      *string `json:"video_url" binding:"omitempty,url"`
	IntroVideoURL *string `json:"intro_video_url" binding:"omitempty,url"`

	Level *string `json:"level" binding:"omitempty,oneof=beginner intermediate advanced"`

	LearningOutcomes *[]string `json:"learning_outcomes"`
	Requirements     *[]string `json:"requirements"`

	Courses *[]ProgramCourseInput `json:"courses" binding:"omitempty,dive"`
}

// ============================================================
// Response
// ============================================================
type UpskillProgramResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`

	SubtotalCents   int64   `json:"subtotal_cents"`
	PriceCents      int64   `json:"price_cents"`
	DiscountCents   int64   `json:"discount_cents"`
	DiscountPercent float64 `json:"discount_percent"`

	Image         string `json:"image,omitempty"`
	ThumbnailURL  string `json:"thumbnail_url,omitempty"`
	CoverImageURL string `json:"cover_image_url,omitempty"`
	VideoURL      string `json:"video_url,omitempty"`
	IntroVideoURL string `json:"intro_video_url,omitempty"`

	Level string `json:"level"`

	LearningOutcomes []string `json:"learning_outcomes"`
	Requirements     []string `json:"requirements"`

	Courses []ProgramCourseResponse `json:"courses,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ============================================================
// List / envelopes
// ============================================================
type ListUpskillProgramsQuery struct {
	Page      int    `form:"page,default=1" binding:"min=1"`
	Limit     int    `form:"limit,default=20" binding:"min=1,max=100"`
	Search    string `form:"search"`
	IsActive  string `form:"is_active"`
	Level     string `form:"level"`
	SortBy    string `form:"sort_by,default=created_at"`
	SortOrder string `form:"sort_order,default=desc"`
}

type SingleUpskillProgramResponse struct {
	Data UpskillProgramResponse `json:"data"`
}

type PaginatedUpskillProgramsResponse struct {
	Data       []UpskillProgramResponse `json:"data"`
	Total      int64                    `json:"total"`
	Page       int                      `json:"page"`
	Limit      int                      `json:"limit"`
	TotalPages int                      `json:"total_pages"`
}



// ============================================================
// Helper: encode/decode JSON arrays
// ============================================================
func decodeStringArray(raw datatypes.JSON) []string {
	if len(raw) == 0 {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return []string{}
	}
	if out == nil {
		return []string{}
	}
	return out
}

func encodeStringArray(values []string) datatypes.JSON {
	if values == nil {
		values = []string{}
	}
	b, err := json.Marshal(values)
	if err != nil {
		return datatypes.JSON([]byte("[]"))
	}
	return datatypes.JSON(b)
}

// ============================================================
// Mapping helpers
// ============================================================
func FromUpskillProgramCourseModel(pc *models.UpskillProgramCourse) ProgramCourseResponse {
	resp := ProgramCourseResponse{
		ID:          pc.ID,
		CourseID:    pc.CourseID,
		CourseOrder: pc.CourseOrder,
		IsRequired:  pc.IsRequired,
	}
	if pc.Course.ID != uuid.Nil {
		resp.Course = &CourseMiniResponse{
			ID:           pc.Course.ID,
			Title:        pc.Course.Title,
			Code:         pc.Course.Code,
			Slug:         pc.Course.Slug,
			ThumbnailURL: pc.Course.ThumbnailURL,
			Level:        string(pc.Course.Level),
		}
	}
	return resp
}

func FromUpskillProgramModel(p *models.UpskillProgram, includeCourses bool) UpskillProgramResponse {
	resp := UpskillProgramResponse{
		ID:               p.ID,
		Name:             p.Name,
		Slug:             p.Slug,
		Description:      p.Description,
		IsActive:         p.IsActive,
		SubtotalCents:    p.SubtotalCents,
		PriceCents:       p.PriceCents,
		DiscountCents:    p.DiscountCents,
		DiscountPercent:  p.DiscountPercent,
		Image:            p.Image,
		ThumbnailURL:     p.ThumbnailURL,
		CoverImageURL:    p.CoverImageURL,
		VideoURL:         p.VideoURL,
		IntroVideoURL:    p.IntroVideoURL,
		Level:            p.Level,
		LearningOutcomes: decodeStringArray(p.LearningOutcomes),
		Requirements:     decodeStringArray(p.Requirements),
		CreatedAt:        p.CreatedAt,
		UpdatedAt:        p.UpdatedAt,
	}
	if includeCourses {
		resp.Courses = make([]ProgramCourseResponse, 0, len(p.Courses))
		for i := range p.Courses {
			resp.Courses = append(resp.Courses, FromUpskillProgramCourseModel(&p.Courses[i]))
		}
	}
	return resp
}