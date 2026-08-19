package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourhandle/seo-checker/internal/database"
	"github.com/yourhandle/seo-checker/internal/models"
	"github.com/yourhandle/seo-checker/internal/services"
	"gorm.io/gorm"
)

// maxAuditAttempts bounds retries on transient PSI failures (Google 429 rate
// limiting / shared-quota exhaustion). Each attempt carries its own 60s
// context timeout, so a single job's worst case stays bounded (attempts × 60s
// plus the backoff delays) instead of hammering the quota forever.
const maxAuditAttempts = 3

// rateLimitBackoff is the delay between retries after a PSI 429, indexed by
// attempt-1. Must hold at least maxAuditAttempts-1 entries; overridden to
// tiny values in tests.
var rateLimitBackoff = []time.Duration{10 * time.Second, 30 * time.Second}

type AuditJob struct {
	AuditRunID uuid.UUID
	URLID      uuid.UUID
	URL        string
}

type AuditHandler struct {
	db         *gorm.DB
	psiService services.PSIService
	jobChan    chan<- AuditJob
}

func NewAuditHandler(db *gorm.DB, psiService services.PSIService, jobChan chan<- AuditJob) *AuditHandler {
	return &AuditHandler{
		db:         db,
		psiService: psiService,
		jobChan:    jobChan,
	}
}

func (h *AuditHandler) TriggerAudit(c *gin.Context) {
	urlIDStr := c.Param("id")
	urlID, err := uuid.Parse(urlIDStr)
	if err != nil {
		SendError(c, http.StatusBadRequest, "Invalid URL UUID format", "INVALID_URL_ID")
		return
	}

	var urlObj models.URL
	if err := h.db.First(&urlObj, "id = ?", urlID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			SendError(c, http.StatusNotFound, "URL not found", "NOT_FOUND")
		} else {
			SendDBError(c, err)
		}
		return
	}

	// Reject duplicate in-flight audits: a URL with a pending/running run must
	// not be re-triggered. Otherwise clients (or abuse) can stack up an
	// unbounded queue of identical audits against the same target.
	var inflight int64
	if err := h.db.Model(&models.AuditRun{}).
		Where("url_id = ? AND status IN ?", urlID, []string{"pending", "running"}).
		Count(&inflight).Error; err != nil {
		SendDBError(c, err)
		return
	}
	if inflight > 0 {
		SendError(c, http.StatusConflict, "an audit for this URL is already pending or running", "AUDIT_IN_PROGRESS")
		return
	}

	// Buat AuditRun baru status pending
	auditRun := models.AuditRun{
		ID:          uuid.New(),
		URLID:       urlID,
		TriggeredAt: time.Now(),
		Status:      "pending",
		Source:      "manual",
	}

	if err := h.db.Create(&auditRun).Error; err != nil {
		// A concurrent request may have created an in-flight run for this URL
		// between our count check and this insert. The DB partial unique index
		// is the hard arbiter: map the violation to a clean 409.
		if database.IsUniqueViolation(err) {
			SendError(c, http.StatusConflict, "an audit for this URL is already pending or running", "AUDIT_IN_PROGRESS")
			return
		}
		SendDBError(c, err)
		return
	}

	// Kirim ke channel (async)
	select {
	case h.jobChan <- AuditJob{
		AuditRunID: auditRun.ID,
		URLID:      urlID,
		URL:        urlObj.URL,
	}:
		c.JSON(http.StatusAccepted, auditRun)
	default:
		// Queue penuh
		auditRun.Status = "failed"
		errMsg := "Audit queue is full"
		auditRun.ErrorMessage = &errMsg
		if err := h.db.Save(&auditRun).Error; err != nil {
			slog.Error("failed to persist queue-full run", "audit_run_id", auditRun.ID, "error", err)
		}
		slog.Warn("audit queue full, rejecting trigger", "url_id", urlID, "audit_run_id", auditRun.ID)
		SendError(c, http.StatusServiceUnavailable, "Audit queue is full, try again later", "QUEUE_FULL")
	}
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

	var runs []models.AuditRun
	// Ambil tanpa raw_json untuk list historis agar performa ringan
	if err := h.db.Select("id, url_id, triggered_at, performance_score, accessibility_score, best_practices_score, seo_score, lcp, cls, tbt, inp, ttfb, fcp, source, status, error_message, created_at").
		Where("url_id = ?", urlID).
		Order("triggered_at desc").
		Limit(limit).
		Offset(offset).
		Find(&runs).Error; err != nil {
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

	var run models.AuditRun
	if light {
		err = h.db.Select("id, url_id, triggered_at, performance_score, accessibility_score, best_practices_score, seo_score, lcp, cls, tbt, inp, ttfb, fcp, source, status, error_message, created_at").
			First(&run, "id = ?", id).Error
	} else {
		err = h.db.First(&run, "id = ?", id).Error
	}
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

// StartAuditWorker processes the audit queue asynchronously with a fixed pool of worker goroutines.
func StartAuditWorker(ctx context.Context, db *gorm.DB, psiService services.PSIService, jobChan <-chan AuditJob, workerConcurrency int) {
	var wg sync.WaitGroup

	slog.Info("starting audit worker", "concurrency", workerConcurrency)

	for i := 0; i < workerConcurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobChan:
					if !ok {
						return
					}
					processAuditJob(db, psiService, job)
				}
			}
		}()
	}

	wg.Wait()
	slog.Info("all audit workers finished")
}

func processAuditJob(db *gorm.DB, psiService services.PSIService, job AuditJob) {
	// A panic in one job must not kill the worker goroutine (and stall that
	// run forever). Mark the run failed so the schedulers can move on.
	defer func() {
		if r := recover(); r != nil {
			slog.Error("audit worker recovered from panic", "audit_run_id", job.AuditRunID, "url_id", job.URLID, "panic", r)
			errMsg := "worker crashed during audit"
			if err := db.Model(&models.AuditRun{}).
				Where("id = ?", job.AuditRunID).
				Updates(models.AuditRun{Status: "failed", ErrorMessage: &errMsg}).Error; err != nil {
				slog.Error("failed to mark crashed run as failed", "audit_run_id", job.AuditRunID, "error", err)
			}
		}
	}()

	if err := db.Model(&models.AuditRun{}).Where("id = ?", job.AuditRunID).Update("status", "running").Error; err != nil {
		// The run likely no longer exists (deleted URL); nothing to do.
		slog.Warn("failed to set audit run to running", "audit_run_id", job.AuditRunID, "error", err)
		return
	}

	// Panggil PSI API with bounded retries on the Google 429 (shared quota
	// exhaustion). A rate-limit storm previously failed every run en masse;
	// now a job gets a short backoff before it is marked failed, so a brief
	// quota spike does not permanently lose audits.
	var res *models.AuditRun
	var err error
	attempt := 0
	for attempt = 1; attempt <= maxAuditAttempts; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		res, err = psiService.RunAudit(ctx, job.URL, "mobile")
		cancel()

		if err == nil {
			break
		}
		if !errors.Is(err, services.ErrRateLimited) || attempt == maxAuditAttempts {
			break
		}
		delay := rateLimitBackoff[attempt-1]
		slog.Warn("psi rate limited, retrying",
			"url", job.URL, "audit_run_id", job.AuditRunID,
			"attempt", attempt, "max_attempts", maxAuditAttempts, "retry_in", delay)
		time.Sleep(delay)
	}

	if err != nil {
		status := "failed"
		errMsg := err.Error()
		slog.Warn("psi audit failed", "url", job.URL, "audit_run_id", job.AuditRunID, "attempt", attempt, "error", errMsg)
		if uerr := db.Model(&models.AuditRun{}).Where("id = ?", job.AuditRunID).Updates(models.AuditRun{
			Status:       status,
			ErrorMessage: &errMsg,
		}).Error; uerr != nil {
			slog.Error("failed to persist failed audit run", "audit_run_id", job.AuditRunID, "error", uerr)
		}
		return
	}

	if err := db.Model(&models.AuditRun{}).Where("id = ?", job.AuditRunID).Updates(models.AuditRun{
		Status:             "done",
		PerformanceScore:   res.PerformanceScore,
		AccessibilityScore: res.AccessibilityScore,
		BestPracticesScore: res.BestPracticesScore,
		SEOScore:           res.SEOScore,
		LCP:                res.LCP,
		CLS:                res.CLS,
		TBT:                res.TBT,
		INP:                res.INP,
		TTFB:               res.TTFB,
		FCP:                res.FCP,
		RawJSON:            res.RawJSON,
	}).Error; err != nil {
		slog.Error("failed to persist completed audit run", "audit_run_id", job.AuditRunID, "error", err)
	}

	if err := db.Model(&models.URL{}).Where("id = ?", job.URLID).Update("last_audit_at", time.Now()).Error; err != nil {
		slog.Warn("failed to update last_audit_at", "url_id", job.URLID, "error", err)
	}
}
