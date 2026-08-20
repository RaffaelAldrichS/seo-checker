package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/auditpipeline"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuditHandler struct {
	auditRepo repository.AuditRepository
	pipe      *auditpipeline.Pipeline
}

func NewAuditHandler(auditRepo repository.AuditRepository, pipe *auditpipeline.Pipeline) *AuditHandler {
	return &AuditHandler{
		auditRepo: auditRepo,
		pipe:      pipe,
	}
}

func (h *AuditHandler) TriggerAudit(c *gin.Context) {
	urlIDStr := c.Param("id")
	urlID, err := uuid.Parse(urlIDStr)
	if err != nil {
		SendError(c, http.StatusBadRequest, "Invalid URL UUID format", "INVALID_URL_ID")
		return
	}

	var accepted []models.AuditRun
	var anyInProgress, anyQueueFull bool

	for _, strategy := range auditpipeline.Strategies() {
		run, err := h.pipe.Submit(c.Request.Context(), urlID, strategy, auditpipeline.SourceManual)
		switch {
		case err == nil:
			accepted = append(accepted, *run)
		case errors.Is(err, auditpipeline.ErrURLNotFound):
			SendError(c, http.StatusNotFound, "URL not found", "NOT_FOUND")
			return
		case errors.Is(err, auditpipeline.ErrInProgress):
			anyInProgress = true
		case errors.Is(err, auditpipeline.ErrQueueFull):
			anyQueueFull = true
		default:
			SendDBError(c, err)
			return
		}
	}

	if len(accepted) == 0 {
		if anyInProgress {
			SendError(c, http.StatusConflict, "an audit for this URL is already pending or running", "AUDIT_IN_PROGRESS")
			return
		}
		if anyQueueFull {
			SendError(c, http.StatusServiceUnavailable, "Audit queue is full, try again later", "QUEUE_FULL")
			return
		}
	}

	c.JSON(http.StatusAccepted, accepted)
}

// Pagination bounds for GetAuditHistory: default 50, hard cap 100 so a single
// request can never pull the whole audit_runs table. Effective values are
// echoed in X-Pagination-* headers so a caller whose limit was clamped knows
// the payload is truncated. (Offset pagination is kept as-is; keyset
// pagination is a separate, deferred improvement.)
const (
	defaultHistoryLimit = 50
	maxHistoryLimit     = 100
)

// parseHistoryPagination reads and sanitizes the limit/offset query params.
// Malformed, zero or negative values fall back to the defaults instead of
// being rejected, which matches the pre-existing permissive behavior.
func parseHistoryPagination(c *gin.Context) (limit, offset int) {
	limit = defaultHistoryLimit
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > maxHistoryLimit {
		limit = maxHistoryLimit
	}

	offset = 0
	if raw := c.Query("offset"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			offset = n
		}
	}
	return limit, offset
}

func (h *AuditHandler) GetAuditHistory(c *gin.Context) {
	urlIDStr := c.Param("id")
	urlID, err := uuid.Parse(urlIDStr)
	if err != nil {
		SendError(c, http.StatusBadRequest, "Invalid URL UUID format", "INVALID_URL_ID")
		return
	}

	limit, offset := parseHistoryPagination(c)
	// Echo the effective pagination so a clamped caller knows how many rows to
	// expect and that more may exist (count == limit is a truncation signal).
	c.Header("X-Pagination-Limit", strconv.Itoa(limit))
	c.Header("X-Pagination-Offset", strconv.Itoa(offset))

	runs, err := h.auditRepo.GetHistoryByURLID(urlID, limit, offset)
	if err != nil {
		SendDBError(c, err)
		return
	}

	c.Header("X-Pagination-Count", strconv.Itoa(len(runs)))
	c.JSON(http.StatusOK, runs)
}

func (h *AuditHandler) GetGlobalAuditHistory(c *gin.Context) {
	limit, offset := parseHistoryPagination(c)
	c.Header("X-Pagination-Limit", strconv.Itoa(limit))
	c.Header("X-Pagination-Offset", strconv.Itoa(offset))

	runs, err := h.auditRepo.GetGlobalHistory(limit, offset)
	if err != nil {
		SendDBError(c, err)
		return
	}

	c.Header("X-Pagination-Count", strconv.Itoa(len(runs)))
	c.JSON(http.StatusOK, runs)
}

func (h *AuditHandler) GetAuditDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		SendError(c, http.StatusBadRequest, "Invalid Audit UUID format", "INVALID_AUDIT_ID")
		return
	}

	// Light reads (polling) skip the multi-MB raw_json payload; the full run is
	// only fetched once when the user actually opens the detail page.
	light := c.Query("light") == "1"

	run, err := h.auditRepo.GetDetailByID(id, light)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			SendError(c, http.StatusNotFound, "Audit run not found", "NOT_FOUND")
		} else {
			SendDBError(c, err)
		}
		return
	}

	c.JSON(http.StatusOK, run)
}
