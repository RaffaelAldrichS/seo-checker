package handlers

import (
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type URLHandler struct {
	repo        repository.URLRepository
	settingRepo repository.SettingRepository
}

func NewURLHandler(repo repository.URLRepository, settingRepo repository.SettingRepository) *URLHandler {
	return &URLHandler{repo: repo, settingRepo: settingRepo}
}

type CreateURLRequest struct {
	Label                string `json:"label" binding:"required,max=100"`
	URL                  string `json:"url" binding:"required,url"`
	CheckIntervalMinutes int    `json:"check_interval_minutes"`
}

type UpdateURLRequest struct {
	Label                string `json:"label" binding:"required,max=100"`
	CheckIntervalMinutes int    `json:"check_interval_minutes"`
	IsActive             *bool  `json:"is_active" binding:"required"`
}

func (h *URLHandler) Create(c *gin.Context) {
	var req CreateURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, err.Error(), "INVALID_INPUT")
		return
	}

	parsedURL, err := url.ParseRequestURI(req.URL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		SendError(c, http.StatusBadRequest, "Invalid URL scheme, must be http or https", "INVALID_URL")
		return
	}

	interval := req.CheckIntervalMinutes
	if interval <= 0 {
		interval = 1440 // fallback default
		if h.settingRepo != nil {
			if setting, err := h.settingRepo.Get("default_check_interval"); err == nil && setting.Value != "" {
				if val, parseErr := strconv.Atoi(setting.Value); parseErr == nil && val > 0 {
					interval = val
				}
			}
		}
	}

	newURL := models.URL{
		ID:                   uuid.New(),
		Label:                req.Label,
		URL:                  req.URL,
		CheckIntervalMinutes: interval,
		IsActive:             true,
	}

	if err := h.repo.Create(&newURL); err != nil {
		SendDBError(c, err)
		return
	}

	c.JSON(http.StatusCreated, newURL)
}

func (h *URLHandler) List(c *gin.Context) {
	urls, err := h.repo.List()
	if err != nil {
		SendDBError(c, err)
		return
	}

	if len(urls) == 0 {
		c.JSON(http.StatusOK, []models.URL{})
		return
	}

	c.JSON(http.StatusOK, urls)
}

func (h *URLHandler) Get(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		SendError(c, http.StatusBadRequest, "Invalid UUID format", "INVALID_ID")
		return
	}

	urlObj, err := h.repo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			SendError(c, http.StatusNotFound, "URL not found", "NOT_FOUND")
		} else {
			SendDBError(c, err)
		}
		return
	}

	c.JSON(http.StatusOK, urlObj)
}

func (h *URLHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		SendError(c, http.StatusBadRequest, "Invalid UUID format", "INVALID_ID")
		return
	}

	var req UpdateURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, err.Error(), "INVALID_INPUT")
		return
	}

	urlObj, err := h.repo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			SendError(c, http.StatusNotFound, "URL not found", "NOT_FOUND")
		} else {
			SendDBError(c, err)
		}
		return
	}

	interval := req.CheckIntervalMinutes
	if interval <= 0 {
		interval = 1440 // Default to 1 day if invalid
	}

	urlObj.Label = req.Label
	urlObj.CheckIntervalMinutes = interval
	urlObj.IsActive = *req.IsActive
	urlObj.UpdatedAt = time.Now()

	if err := h.repo.Update(urlObj); err != nil {
		SendDBError(c, err)
		return
	}

	c.JSON(http.StatusOK, urlObj)
}

func (h *URLHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		SendError(c, http.StatusBadRequest, "Invalid UUID format", "INVALID_ID")
		return
	}

	urlObj, err := h.repo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			SendError(c, http.StatusNotFound, "URL not found", "NOT_FOUND")
		} else {
			SendDBError(c, err)
		}
		return
	}

	if err := h.repo.Delete(urlObj); err != nil {
		SendDBError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "URL and its audit runs deleted successfully"})
}
