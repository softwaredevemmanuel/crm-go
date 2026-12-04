package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"crm-go/dto"
	"crm-go/models"
)

var (
	ErrEnrollmentNotFound     = errors.New("enrollment not found")
	ErrAlreadyEnrolled        = errors.New("user is already enrolled in this program")
	ErrProgramInactive        = errors.New("cannot enroll in an inactive program")
	ErrUserNotFound           = errors.New("user not found")
	ErrProgramNotFound        = errors.New("program not found")
)

type UpskillEnrollmentService struct {
	DB *gorm.DB
}

func NewUpskillEnrollmentService(db *gorm.DB) *UpskillEnrollmentService {
	return &UpskillEnrollmentService{DB: db}
}

// ---------- Create ----------
func (s *UpskillEnrollmentService) Create(req dto.CreateEnrollmentRequest) (*models.UpskillEnrollment, error) {
	// Validate user exists
	var userCount int64
	if err := s.DB.Model(&models.User{}).Where("id = ?", req.UserID).Count(&userCount).Error; err != nil {
		return nil, err
	}
	if userCount == 0 {
		return nil, ErrUserNotFound
	}

	// Validate program exists & is active
	var program models.UpskillProgram
	if err := s.DB.First(&program, "id = ?", req.ProgramID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProgramNotFound
		}
		return nil, err
	}
	if !program.IsActive {
		return nil, ErrProgramInactive
	}

	// Prevent duplicates
	var existing int64
	if err := s.DB.Model(&models.UpskillEnrollment{}).
		Where("user_id = ? AND program_id = ?", req.UserID, req.ProgramID).
		Count(&existing).Error; err != nil {
		return nil, err
	}
	if existing > 0 {
		return nil, ErrAlreadyEnrolled
	}

	status := models.EnrollmentEnrolled
	if req.Status != "" {
		status = models.EnrollmentStatus(req.Status)
	}

	enrollment := &models.UpskillEnrollment{
		UserID:     req.UserID,
		ProgramID:  req.ProgramID,
		Status:     status,
		EnrolledAt: time.Now(),
	}

	if err := s.DB.Create(enrollment).Error; err != nil {
		return nil, err
	}
	return s.GetByID(enrollment.ID)
}

// ---------- Bulk Enroll ----------
func (s *UpskillEnrollmentService) BulkEnroll(req dto.BulkEnrollRequest) (*dto.BulkEnrollResponse, error) {
	// Validate program exists & is active
	var program models.UpskillProgram
	if err := s.DB.First(&program, "id = ?", req.ProgramID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProgramNotFound
		}
		return nil, err
	}
	if !program.IsActive {
		return nil, ErrProgramInactive
	}

	resp := &dto.BulkEnrollResponse{}

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		for _, userID := range req.UserIDs {
			// Validate user exists
			var userCount int64
			if err := tx.Model(&models.User{}).Where("id = ?", userID).Count(&userCount).Error; err != nil {
				return err
			}
			if userCount == 0 {
				resp.Skipped++
				resp.SkippedIDs = append(resp.SkippedIDs, userID)
				continue
			}

			// Skip duplicates
			var existing int64
			if err := tx.Model(&models.UpskillEnrollment{}).
				Where("user_id = ? AND program_id = ?", userID, req.ProgramID).
				Count(&existing).Error; err != nil {
				return err
			}
			if existing > 0 {
				resp.Skipped++
				resp.SkippedIDs = append(resp.SkippedIDs, userID)
				continue
			}

			enrollment := models.UpskillEnrollment{
				UserID:     userID,
				ProgramID:  req.ProgramID,
				Status:     models.EnrollmentEnrolled,
				EnrolledAt: time.Now(),
			}
			if err := tx.Create(&enrollment).Error; err != nil {
				return err
			}
			resp.Enrolled++
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	resp.Message = fmt.Sprintf("Enrolled %d users. Skipped %d.", resp.Enrolled, resp.Skipped)
	return resp, nil
}

// ---------- Get ----------
func (s *UpskillEnrollmentService) GetByID(id uuid.UUID) (*models.UpskillEnrollment, error) {
	var e models.UpskillEnrollment
	err := s.DB.
		Preload("User").
		Preload("Program").
		First(&e, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrEnrollmentNotFound
	}
	return &e, err
}

// ---------- List ----------
func (s *UpskillEnrollmentService) List(q dto.ListEnrollmentsQuery) ([]models.UpskillEnrollment, int64, error) {
	var (
		enrollments []models.UpskillEnrollment
		total       int64
	)

	// Build the base query
	query := s.DB.Model(&models.UpskillEnrollment{})

	if q.Search != "" {
		term := "%" + strings.ToLower(q.Search) + "%"
		// Join users to search by name/email
		query = query.
			Joins("LEFT JOIN users ON users.id = upskill_enrollments.user_id").
			Where(
				"LOWER(users.first_name) LIKE ? OR LOWER(users.last_name) LIKE ? OR LOWER(users.email) LIKE ?",
				term, term, term,
			)
	}
	if q.Status != "" {
		query = query.Where("status = ?", q.Status)
	}
	if q.ProgramID != "" {
		if uid, err := uuid.Parse(q.ProgramID); err == nil {
			query = query.Where("program_id = ?", uid)
		}
	}
	if q.UserID != "" {
		if uid, err := uuid.Parse(q.UserID); err == nil {
			query = query.Where("user_id = ?", uid)
		}
	}

	// --- Fix: Use a count subquery to avoid DISTINCT + ORDER BY conflicts ---
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	allowedSort := map[string]bool{
		"enrolled_at": true, "created_at": true, "updated_at": true, "status": true,
	}
	sortBy := q.SortBy
	if !allowedSort[sortBy] {
		sortBy = "enrolled_at"
	}
	order := strings.ToLower(q.SortOrder)
	if order != "asc" && order != "desc" {
		order = "desc"
	}

	offset := (q.Page - 1) * q.Limit
	if err := query.
		Preload("User").
		Preload("Program").
		// Now we can safely order because we're not doing DISTINCT anymore
		Order(fmt.Sprintf("upskill_enrollments.%s %s", sortBy, order)).
		Offset(offset).Limit(q.Limit).
		Find(&enrollments).Error; err != nil {
		return nil, 0, err
	}
	return enrollments, total, nil
}

// ---------- List by program ----------
func (s *UpskillEnrollmentService) ListByProgram(programID uuid.UUID, q dto.ListEnrollmentsQuery) ([]models.UpskillEnrollment, int64, error) {
	q.ProgramID = programID.String()
	return s.List(q)
}

// ---------- List by user ----------
func (s *UpskillEnrollmentService) ListByUser(userID uuid.UUID, q dto.ListEnrollmentsQuery) ([]models.UpskillEnrollment, int64, error) {
	q.UserID = userID.String()
	return s.List(q)
}

// ---------- Update ----------
func (s *UpskillEnrollmentService) Update(id uuid.UUID, req dto.UpdateEnrollmentRequest) (*models.UpskillEnrollment, error) {
	e, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Status != nil {
		e.Status = models.EnrollmentStatus(*req.Status)
	}

	if err := s.DB.Save(e).Error; err != nil {
		return nil, err
	}
	return s.GetByID(id)
}

// ---------- Delete (unenroll) ----------
func (s *UpskillEnrollmentService) Delete(id uuid.UUID) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	return s.DB.Delete(&models.UpskillEnrollment{}, "id = ?", id).Error
}

// ---------- Stats ----------
func (s *UpskillEnrollmentService) StatsForProgram(programID uuid.UUID) (*dto.EnrollmentStatsResponse, error) {
	stats := &dto.EnrollmentStatsResponse{ProgramID: programID}

	if err := s.DB.Model(&models.UpskillEnrollment{}).
		Where("program_id = ?", programID).
		Count(&stats.Total).Error; err != nil {
		return nil, err
	}

	_ = s.DB.Model(&models.UpskillEnrollment{}).
		Where("program_id = ? AND status = ?", programID, models.EnrollmentEnrolled).
		Count(&stats.Enrolled).Error
	_ = s.DB.Model(&models.UpskillEnrollment{}).
		Where("program_id = ? AND status = ?", programID, models.EnrollmentInProgress).
		Count(&stats.InProgress).Error
	_ = s.DB.Model(&models.UpskillEnrollment{}).
		Where("program_id = ? AND status = ?", programID, models.EnrollmentCompleted).
		Count(&stats.Completed).Error
	_ = s.DB.Model(&models.UpskillEnrollment{}).
		Where("program_id = ? AND status = ?", programID, models.EnrollmentDropped).
		Count(&stats.Dropped).Error
	_ = s.DB.Model(&models.UpskillEnrollment{}).
		Where("program_id = ? AND status = ?", programID, models.EnrollmentSuspended).
		Count(&stats.Suspended).Error

	return stats, nil
}