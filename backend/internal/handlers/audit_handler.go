package handlers

import (
	"context"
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
			SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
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
		SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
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
		SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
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

func (h *AuditHandler) GetAuditHistory(c *gin.Context) {
	urlIDStr := c.Param("id")
	urlID, err := uuid.Parse(urlIDStr)
	if err != nil {
		SendError(c, http.StatusBadRequest, "Invalid URL UUID format", "INVALID_URL_ID")
		return
	}

	// Pagination
	limitStr := c.DefaultQuery("limit", "50")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	var runs []models.AuditRun
	// Ambil tanpa raw_json untuk list historis agar performa ringan
	if err := h.db.Select("id, url_id, triggered_at, performance_score, accessibility_score, best_practices_score, seo_score, lcp, cls, tbt, inp, ttfb, fcp, source, status, error_message, created_at").
		Where("url_id = ?", urlID).
		Order("triggered_at desc").
		Limit(limit).
		Offset(offset).
		Find(&runs).Error; err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
		return
	}

	c.JSON(http.StatusOK, runs)
}

func (h *AuditHandler) GetAuditDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		SendError(c, http.StatusBadRequest, "Invalid Audit UUID format", "INVALID_AUDIT_ID")
		return
	}

	var run models.AuditRun
	if err := h.db.First(&run, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			SendError(c, http.StatusNotFound, "Audit run not found", "NOT_FOUND")
		} else {
			SendError(c, http.StatusInternalServerError, err.Error(), "DB_ERROR")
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

	// Panggil PSI API
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	res, err := psiService.RunAudit(ctx, job.URL, "mobile")
	if err != nil {
		status := "failed"
		errMsg := err.Error()
		slog.Warn("psi audit failed", "url", job.URL, "audit_run_id", job.AuditRunID, "error", errMsg)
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
