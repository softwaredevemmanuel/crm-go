package models

import (
	"time"

	"github.com/google/uuid"
)

type EnrollmentStatus string

const (
	EnrollmentEnrolled    EnrollmentStatus = "enrolled"
	EnrollmentInProgress  EnrollmentStatus = "in_progress"
	EnrollmentCompleted   EnrollmentStatus = "completed"
	EnrollmentDropped     EnrollmentStatus = "dropped"
	EnrollmentSuspended   EnrollmentStatus = "suspended"
)

type UpskillEnrollment struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	UserID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_user_program" json:"user_id"`
	ProgramID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_user_program" json:"program_id"`

	Status     EnrollmentStatus `gorm:"type:varchar(20);not null;default:'enrolled';index" json:"status"`
	EnrolledAt time.Time        `gorm:"not null;default:CURRENT_TIMESTAMP" json:"enrolled_at"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User    User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Program UpskillProgram `gorm:"foreignKey:ProgramID" json:"program,omitempty"`
}

func (UpskillEnrollment) TableName() string { return "upskill_enrollments" }