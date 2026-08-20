package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/config"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/repository"
	"github.com/gin-gonic/gin"
)

type SettingsHandler struct {
	repo repository.SettingRepository
	cfg  *config.Config
}

func NewSettingsHandler(repo repository.SettingRepository, cfg *config.Config) *SettingsHandler {
	return &SettingsHandler{repo: repo, cfg: cfg}
}

// SettingsPayload defines the structure for GET and PUT
type SettingsPayload struct {
	PSIAPIKey            string `json:"psi_api_key"`
	DefaultCheckInterval int    `json:"default_check_interval"`
	RetentionDays        int    `json:"retention_days"`
}

func (h *SettingsHandler) Get(c *gin.Context) {
	// Fallback mechanism: Read from DB first, if not found then read from Config
	payload := SettingsPayload{
		DefaultCheckInterval: 1440, // 1 day
		RetentionDays:        h.cfg.RetentionDays,
	}

	// 1. Retention Days
	if setting, err := h.repo.Get("retention_days"); err == nil {
		if val, parseErr := strconv.Atoi(setting.Value); parseErr == nil {
			payload.RetentionDays = val
		}
	}

	// 2. Default Check Interval
	if setting, err := h.repo.Get("default_check_interval"); err == nil {
		if val, parseErr := strconv.Atoi(setting.Value); parseErr == nil {
			payload.DefaultCheckInterval = val
		}
	}

	// 3. PSI API Key
	apiKey := h.cfg.PSIAPIKey
	if setting, err := h.repo.Get("psi_api_key"); err == nil {
		apiKey = setting.Value
	}

	// Mask API key before sending to frontend
	if len(apiKey) > 8 {
		payload.PSIAPIKey = fmt.Sprintf("%s***%s", apiKey[:4], apiKey[len(apiKey)-4:])
	} else if len(apiKey) > 0 {
		payload.PSIAPIKey = "***" // too short to safely mask
	} else {
		payload.PSIAPIKey = ""
	}

	c.JSON(http.StatusOK, payload)
}

func (h *SettingsHandler) Update(c *gin.Context) {
	var req SettingsPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, err.Error(), "INVALID_INPUT")
		return
	}

	// Save settings. We only update PSI_API_KEY if it's not masked (i.e. user typed a new one)
	if req.PSIAPIKey != "" && req.PSIAPIKey != "***" && len(req.PSIAPIKey) > 4 && req.PSIAPIKey[4:7] != "***" {
		if err := h.repo.Set("psi_api_key", req.PSIAPIKey); err != nil {
			SendDBError(c, err)
			return
		}
	}

	if req.DefaultCheckInterval > 0 {
		if err := h.repo.Set("default_check_interval", strconv.Itoa(req.DefaultCheckInterval)); err != nil {
			SendDBError(c, err)
			return
		}
	}

	if req.RetentionDays >= 0 {
		if err := h.repo.Set("retention_days", strconv.Itoa(req.RetentionDays)); err != nil {
			SendDBError(c, err)
			return
		}
	}

	// Note: Some settings might require reloading backend services to take effect (e.g. PSI_API_KEY).
	// We'll update the PSI service via a wrapper or dynamic lookup later if needed.

	c.JSON(http.StatusOK, gin.H{"message": "Settings updated successfully"})
}
