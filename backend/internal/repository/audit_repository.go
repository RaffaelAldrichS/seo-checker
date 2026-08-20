package repository

import (
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuditRepository interface {
	Create(auditRun *models.AuditRun) error
	CreateBatch(auditRuns []models.AuditRun) error
	CountInflightByURLID(urlID uuid.UUID) (int64, error)
	GetHistoryByURLID(urlID uuid.UUID, limit, offset int) ([]models.AuditRun, error)
	GetGlobalHistory(limit, offset int) ([]models.AuditRun, error)
	GetDetailByID(id uuid.UUID, light bool) (*models.AuditRun, error)
	ListActive() ([]models.AuditRun, error)
	UpdateStatus(id uuid.UUID, status string) error
	Update(id uuid.UUID, updates models.AuditRun) error
	UpdateWithMap(id uuid.UUID, updates map[string]interface{}) error
}

type auditRepository struct {
	db *gorm.DB
}

func NewAuditRepository(db *gorm.DB) AuditRepository {
	return &auditRepository{db: db}
}

func (r *auditRepository) Create(auditRun *models.AuditRun) error {
	return r.db.Create(auditRun).Error
}

// CreateBatch inserts all runs in a single transaction. Used for the dual
// mobile+desktop trigger so either both runs are created or, on a partial
// unique-index violation, the whole batch rolls back — never an orphaned
// pending run without a job.
func (r *auditRepository) CreateBatch(auditRuns []models.AuditRun) error {
	return r.db.Create(&auditRuns).Error
}

func (r *auditRepository) CountInflightByURLID(urlID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.AuditRun{}).
		Where("url_id = ? AND status IN ?", urlID, []string{"pending", "running"}).
		Count(&count).Error
	return count, err
}

func (r *auditRepository) GetHistoryByURLID(urlID uuid.UUID, limit, offset int) ([]models.AuditRun, error) {
	var runs []models.AuditRun
	err := r.db.Select("id, url_id, strategy, triggered_at, performance_score, accessibility_score, best_practices_score, seo_score, lcp, cls, tbt, inp, ttfb, fcp, source, status, error_message, created_at").
		Where("url_id = ?", urlID).
		Order("triggered_at desc").
		Limit(limit).
		Offset(offset).
		Find(&runs).Error
	return runs, err
}

func (r *auditRepository) GetGlobalHistory(limit, offset int) ([]models.AuditRun, error) {
	var runs []models.AuditRun
	err := r.db.Preload("URL").
		Select("id, url_id, strategy, triggered_at, performance_score, accessibility_score, best_practices_score, seo_score, lcp, cls, tbt, inp, ttfb, fcp, source, status, error_message, created_at").
		Order("triggered_at desc").
		Limit(limit).
		Offset(offset).
		Find(&runs).Error
	return runs, err
}

func (r *auditRepository) GetDetailByID(id uuid.UUID, light bool) (*models.AuditRun, error) {
	var run models.AuditRun
	var err error
	if light {
		err = r.db.Select("id, url_id, strategy, triggered_at, performance_score, accessibility_score, best_practices_score, seo_score, lcp, cls, tbt, inp, ttfb, fcp, source, status, error_message, created_at").
			First(&run, "id = ?", id).Error
	} else {
		err = r.db.First(&run, "id = ?", id).Error
	}
	if err != nil {
		return nil, err
	}
	return &run, nil
}

func (r *auditRepository) ListActive() ([]models.AuditRun, error) {
	var runs []models.AuditRun
	if err := r.db.Where("status IN ?", []string{"pending", "running"}).Find(&runs).Error; err != nil {
		return nil, err
	}
	return runs, nil
}

func (r *auditRepository) UpdateStatus(id uuid.UUID, status string) error {
	return r.db.Model(&models.AuditRun{}).Where("id = ?", id).Update("status", status).Error
}

func (r *auditRepository) Update(id uuid.UUID, updates models.AuditRun) error {
	return r.db.Model(&models.AuditRun{}).Where("id = ?", id).Updates(updates).Error
}

func (r *auditRepository) UpdateWithMap(id uuid.UUID, updates map[string]interface{}) error {
	return r.db.Model(&models.AuditRun{}).Where("id = ?", id).Updates(updates).Error
}
