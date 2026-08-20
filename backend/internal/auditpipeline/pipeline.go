package auditpipeline

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/database"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/repository"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/services"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Sentinel errors the pipeline surfaces to callers. Callers map these to HTTP
// status codes (or scheduling decisions) without reaching into repository
// internals.
var (
	// ErrURLNotFound means the monitored URL does not (or no longer) exists.
	ErrURLNotFound = errors.New("url not found")
	// ErrInProgress means a run for this (url, strategy) is already pending or
	// running. Dedup is per strategy, matching the DB partial unique index.
	ErrInProgress = errors.New("audit already in progress for this strategy")
	// ErrQueueFull means the in-process job queue had no free slot.
	ErrQueueFull = errors.New("audit queue is full")
)

// Source constants identify what started a run: a manual trigger or the
// scheduler. They are stored on the AuditRun row in the source column.
const (
	SourceManual    = "manual"
	SourceScheduled = "api"
)

// Strategies are the device profiles an audit can target. Every trigger
// (manual or scheduled) audits both so desktop and mobile can be compared
// over time.
func Strategies() []string {
	return []string{"mobile", "desktop"}
}

// maxAttempts bounds retries on transient PSI failures (Google 429 rate
// limiting / shared-quota exhaustion). Each attempt carries its own 60s
// context timeout, so a single job's worst case stays bounded (attempts × 60s
// plus the backoff delays) instead of hammering the quota forever.
const maxAttempts = 3

// retryBackoff is the delay between retries after a PSI 429, indexed by
// attempt-1. Must hold at least maxAttempts-1 entries; overridden to tiny
// values in tests.
var retryBackoff = []time.Duration{10 * time.Second, 30 * time.Second}

// jobCarries the state of one queued audit run through the worker pool.
type job struct {
	auditRunID uuid.UUID
	urlID      uuid.UUID
	targetURL  string
	strategy   string
}

// queueCapacity bounds how many audit runs can wait for a worker slot. When
// full, Submit rejects with ErrQueueFull and records the run as failed. A var
// (not a const) so tests can shrink it.
var queueCapacity = 50

// Pipeline is the audit execution module. It owns the full lifecycle of an
// audit run — create, dedup, queue, execute, retry, persist — behind one
// seam. Callers (the HTTP handler and the scheduler) only Submit runs and let
// the pipeline decide whether they are queued, rejected as duplicates, or
// rejected because the queue is full.
type Pipeline struct {
	auditRepo repository.AuditRepository
	urlRepo   repository.URLRepository
	psi       services.PSIService

	queue chan job
	pool  int
}

// New wiresthe pipeline to the repository and PSI adapters it executes over.
// pool is the number of worker goroutines that drain the queue.
func New(urlRepo repository.URLRepository, auditRepo repository.AuditRepository, psi services.PSIService, pool int) *Pipeline {
	if pool <= 0 {
		pool = 1
	}
	return &Pipeline{
		auditRepo: auditRepo,
		urlRepo:   urlRepo,
		psi:       psi,
		queue:     make(chan job, queueCapacity),
		pool:      pool,
	}
}

// Submit queues an audit run for the given strategy. It loads the URL (so the
// caller never touches the repository), creates a pending run, and hands it to
// a worker. The DB partial unique index is the hard arbiter of in-flight
// dedup: a concurrent submit for the same (url, strategy) maps to ErrInProgress.
//
// Returns:
//
//	(run, nil)            — accepted, queued
//	(nil, ErrURLNotFound) — the URL does not exist
//	(nil, ErrInProgress)  — an identical run is already pending/running
//	(nil, ErrQueueFull)   — the queue has no free slot
func (p *Pipeline) Submit(ctx context.Context, urlID uuid.UUID, strategy, source string) (*models.AuditRun, error) {
	urlObj, err := p.urlRepo.GetByID(urlID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrURLNotFound
	}
	if err != nil {
		return nil, err
	}

	if strategy == "" {
		strategy = "mobile"
	}

	run := models.AuditRun{
		ID:          uuid.New(),
		URLID:       urlID,
		TriggeredAt: time.Now(),
		Strategy:    strategy,
		Status:      "pending",
		Source:      source,
	}
	if err := p.auditRepo.Create(&run); err != nil {
		// A concurrent submit may have created an in-flight run between our
		// URL load and this insert; the unique index decided, so surface the
		// conflict cleanly.
		if database.IsUniqueViolation(err) {
			return nil, ErrInProgress
		}
		return nil, err
	}

	select {
	case p.queue <- job{auditRunID: run.ID, urlID: urlID, targetURL: urlObj.URL, strategy: strategy}:
		return &run, nil
	default:
		// Queue full: record the run as failed so a client retry sees a
		// terminal state instead of a run stuck pending forever.
		msg := "Audit queue is full"
		run.Status = "failed"
		run.ErrorMessage = &msg
		if err := p.auditRepo.Update(run.ID, run); err != nil {
			slog.Error("auditpipeline: failed to persist queue-full run", "audit_run_id", run.ID, "error", err)
		}
		slog.Warn("auditpipeline: queue full, rejecting run", "url_id", urlID, "audit_run_id", run.ID, "strategy", strategy)
		return nil, ErrQueueFull
	}
}

// Run drains the queue with a fixed pool of worker goroutines. It blocks until
// ctx is cancelled; main runs it in a goroutine.
func (p *Pipeline) Run(ctx context.Context) {
	slog.Info("auditpipeline: starting workers", "concurrency", p.pool)
	var wg sync.WaitGroup
	for i := 0; i < p.pool; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case j, ok := <-p.queue:
					if !ok {
						return
					}
					p.runJob(j)
				}
			}
		}()
	}
	wg.Wait()
	slog.Info("auditpipeline: all workers finished")
}
