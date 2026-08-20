package repository

import (
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type URLRepository interface {
	Create(url *models.URL) error
	List() ([]models.URL, error)
	ListActive() ([]models.URL, error)
	GetByID(id uuid.UUID) (*models.URL, error)
	Update(url *models.URL) error
	Delete(url *models.URL) error
	UpdateLastAuditAt(id uuid.UUID, timeStamp interface{}) error
}

type urlRepository struct {
	db *gorm.DB
}

func NewURLRepository(db *gorm.DB) URLRepository {
	return &urlRepository{db: db}
}

func (r *urlRepository) Create(url *models.URL) error {
	return r.db.Create(url).Error
}

func (r *urlRepository) List() ([]models.URL, error) {
	var urls []models.URL
	if err := r.db.Order("created_at desc").Find(&urls).Error; err != nil {
		return nil, err
	}

	if len(urls) == 0 {
		return urls, nil
	}

	urlIDs := make([]uuid.UUID, len(urls))
	for i, u := range urls {
		urlIDs[i] = u.ID
	}

	var lastRuns []models.AuditRun
	// Use DISTINCT ON for Postgres to fetch the latest mobile 'done' run for each
	// URL. Mobile is the default strategy for the dashboard snapshot; desktop
	// scores are still reachable via the history/detail pages.
	if err := r.db.Raw(`
		SELECT DISTINCT ON (url_id) *
		FROM audit_runs
		WHERE url_id IN ? AND status = 'done' AND strategy = 'mobile'
		ORDER BY url_id, triggered_at DESC
	`, urlIDs).Scan(&lastRuns).Error; err != nil {
		return nil, err
	}

	lastRunMap := make(map[uuid.UUID]models.AuditRun, len(lastRuns))
	for _, run := range lastRuns {
		lastRunMap[run.URLID] = run
	}

	for i := range urls {
		if run, ok := lastRunMap[urls[i].ID]; ok {
			urls[i].AuditRuns = []models.AuditRun{run}
		}
	}

	return urls, nil
}

func (r *urlRepository) ListActive() ([]models.URL, error) {
	var urls []models.URL
	if err := r.db.Where("is_active = ? AND check_interval_minutes > 0", true).Find(&urls).Error; err != nil {
		return nil, err
	}
	return urls, nil
}

func (r *urlRepository) GetByID(id uuid.UUID) (*models.URL, error) {
	var url models.URL
	if err := r.db.First(&url, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &url, nil
}

func (r *urlRepository) Update(url *models.URL) error {
	return r.db.Save(url).Error
}

func (r *urlRepository) Delete(url *models.URL) error {
	return r.db.Delete(url).Error
}

func (r *urlRepository) UpdateLastAuditAt(id uuid.UUID, timeStamp interface{}) error {
	return r.db.Model(&models.URL{}).Where("id = ?", id).Update("last_audit_at", timeStamp).Error
}
