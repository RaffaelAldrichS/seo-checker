package repository

import (
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"gorm.io/gorm"
)

type SettingRepository interface {
	Get(key string) (*models.Setting, error)
	Set(key string, value string) error
	GetAll() ([]models.Setting, error)
}

type settingRepository struct {
	db *gorm.DB
}

func NewSettingRepository(db *gorm.DB) SettingRepository {
	return &settingRepository{db: db}
}

func (r *settingRepository) Get(key string) (*models.Setting, error) {
	var setting models.Setting
	if err := r.db.First(&setting, "key = ?", key).Error; err != nil {
		return nil, err
	}
	return &setting, nil
}

func (r *settingRepository) Set(key string, value string) error {
	var setting models.Setting
	err := r.db.First(&setting, "key = ?", key).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			setting = models.Setting{
				Key:       key,
				Value:     value,
				UpdatedAt: time.Now(),
			}
			return r.db.Create(&setting).Error
		}
		return err
	}

	setting.Value = value
	setting.UpdatedAt = time.Now()
	return r.db.Save(&setting).Error
}

func (r *settingRepository) GetAll() ([]models.Setting, error) {
	var settings []models.Setting
	if err := r.db.Find(&settings).Error; err != nil {
		return nil, err
	}
	return settings, nil
}
