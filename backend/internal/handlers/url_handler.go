package handlers

import (
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourhandle/seo-checker/internal/models"
	"gorm.io/gorm"
)

type URLHandler struct {
	db *gorm.DB
}

func NewURLHandler(db *gorm.DB) *URLHandler {
	return &URLHandler{db: db}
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
		interval = 1440
	}

	newURL := models.URL{
		ID:                   uuid.New(),
		Label:                req.Label,
		URL:                  req.URL,
		CheckIntervalMinutes: interval,
		IsActive:             true,
	}

	if err := h.db.Create(&newURL).Error; err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
		return
	}

	c.JSON(http.StatusCreated, newURL)
}

func (h *URLHandler) List(c *gin.Context) {
	var urls []models.URL
	if err := h.db.Order("created_at desc").Find(&urls).Error; err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
		return
	}

	if len(urls) == 0 {
		c.JSON(http.StatusOK, []models.URL{})
		return
	}

	urlIDs := make([]uuid.UUID, len(urls))
	for i, u := range urls {
		urlIDs[i] = u.ID
	}

	var lastRuns []models.AuditRun
	// Use DISTINCT ON for Postgres to fetch the latest 'done' run for each URL
	// This is a single efficient query to solve the N+1 problem.
	if err := h.db.Raw(`
		SELECT DISTINCT ON (url_id) *
		FROM audit_runs
		WHERE url_id IN ? AND status = 'done'
		ORDER BY url_id, triggered_at DESC
	`, urlIDs).Scan(&lastRuns).Error; err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
		return
	}

	lastRunMap := make(map[uuid.UUID]models.AuditRun, len(lastRuns))
	for _, run := range lastRuns {
		lastRunMap[run.URLID] = run
	}

	// Attach the latest run to each URL
	for i := range urls {
		if run, ok := lastRunMap[urls[i].ID]; ok {
			urls[i].AuditRuns = []models.AuditRun{run}
		}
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

	var urlObj models.URL
	if err := h.db.First(&urlObj, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			SendError(c, http.StatusNotFound, "URL not found", "NOT_FOUND")
		} else {
			SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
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

		var urlObj models.URL
		if err := h.db.First(&urlObj, "id = ?", id).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				SendError(c, http.StatusNotFound, "URL not found", "NOT_FOUND")
			} else {
				SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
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
	
		if err := h.db.Save(&urlObj).Error; err != nil {
			SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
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

	var urlObj models.URL
	if err := h.db.First(&urlObj, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			SendError(c, http.StatusNotFound, "URL not found", "NOT_FOUND")
		} else {
			SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
		}
		return
	}

	if err := h.db.Delete(&urlObj).Error; err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "URL and its audit runs deleted successfully"})
}
