package auditpipeline

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/services"
)

// runJob executes a single queued audit run. A panic in one job must not kill
// the worker goroutine (and stall the run forever): the run is marked failed
// so schedulers and the UI can move on.
func (p *Pipeline) runJob(job job) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("auditpipeline: worker recovered from panic", "audit_run_id", job.auditRunID, "url_id", job.urlID, "panic", r)
			errMsg := "worker crashed during audit"
			if err := p.auditRepo.Update(job.auditRunID, models.AuditRun{Status: "failed", ErrorMessage: &errMsg}); err != nil {
				slog.Error("auditpipeline: failed to mark crashed run as failed", "audit_run_id", job.auditRunID, "error", err)
			}
		}
	}()

	if err := p.auditRepo.UpdateStatus(job.auditRunID, "running"); err != nil {
		// The run likely no longer exists (deleted URL); nothing to do.
		slog.Warn("auditpipeline: failed to set audit run to running", "audit_run_id", job.auditRunID, "error", err)
		return
	}

	// Call the PSI API with bounded retries on the Google 429 (shared quota
	// exhaustion). A rate-limit storm previously failed every run en masse;
	// now a job gets a short backoff before it is marked failed, so a brief
	// quota spike does not permanently lose audits.
	strategy := job.strategy
	if strategy == "" {
		strategy = "mobile"
	}
	var res *models.AuditRun
	var err error
	attempt := 0
	for attempt = 1; attempt <= maxAttempts; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		res, err = p.psi.RunAudit(ctx, job.targetURL, strategy)
		cancel()

		if err == nil {
			break
		}
		if !errors.Is(err, services.ErrRateLimited) || attempt == maxAttempts {
			break
		}
		delay := retryBackoff[attempt-1]
		slog.Warn("auditpipeline: psi rate limited, retrying",
			"url", job.targetURL, "audit_run_id", job.auditRunID,
			"attempt", attempt, "max_attempts", maxAttempts, "retry_in", delay)
		time.Sleep(delay)
	}

	if err != nil {
		status := "failed"
		errMsg := err.Error()
		slog.Warn("auditpipeline: psi audit failed", "url", job.targetURL, "audit_run_id", job.auditRunID, "attempt", attempt, "error", errMsg)
		if uerr := p.auditRepo.Update(job.auditRunID, models.AuditRun{
			Status:       status,
			ErrorMessage: &errMsg,
		}); uerr != nil {
			slog.Error("auditpipeline: failed to persist failed audit run", "audit_run_id", job.auditRunID, "error", uerr)
		}
		return
	}

	if err := p.auditRepo.Update(job.auditRunID, models.AuditRun{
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
	}); err != nil {
		slog.Error("auditpipeline: failed to persist completed audit run", "audit_run_id", job.auditRunID, "error", err)
	}

	if err := p.urlRepo.UpdateLastAuditAt(job.urlID, time.Now()); err != nil {
		slog.Warn("auditpipeline: failed to update last_audit_at", "url_id", job.urlID, "error", err)
	}
}
