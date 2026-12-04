package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/datatypes"

)


type UpskillProgram struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(150);not null;uniqueIndex" json:"name"`
	Slug        string    `gorm:"type:varchar(150);not null;uniqueIndex" json:"slug"`
	Description string    `gorm:"type:text" json:"description"`
	IsActive    bool      `gorm:"not null;default:true;index" json:"is_active"`

	// Totals (denormalized — recomputed from added courses)
	SubtotalCents   int64 `gorm:"not null;default:0" json:"subtotal_cents"`

	// Discount metadata
	PriceCents int64 `gorm:"not null;default:0" json:"unit_price_cents"`
	DiscountCents   int64   `gorm:"not null;default:0" json:"discount_cents"`
	DiscountPercent float64 `gorm:"type:numeric(5,2);default:0" json:"discount_percent"`

		// Media
	Image         string `gorm:"type:text" json:"image"`          // cover (kept for backwards compat)
	ThumbnailURL  string `gorm:"type:text" json:"thumbnail_url"`  // small grid image
	CoverImageURL string `gorm:"type:text" json:"cover_image_url"`// hero banner
	VideoURL      string `gorm:"type:text" json:"video_url"`      // full lesson/trailer
	IntroVideoURL string `gorm:"type:text" json:"intro_video_url"`// short preview

	Level string `gorm:"type:varchar(20);not null;default:'beginner';index;check:chk_level,level IN ('beginner','intermediate','advanced')" json:"level"`
	LearningOutcomes datatypes.JSON `gorm:"type:jsonb;default:'[]'" json:"learning_outcomes"`
	Requirements     datatypes.JSON `gorm:"type:jsonb;default:'[]'" json:"requirements"`

	
	Courses []UpskillProgramCourse `gorm:"foreignKey:ProgramID;constraint:OnDelete:CASCADE" json:"courses,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (UpskillProgram) TableName() string { return "upskill_programs" }