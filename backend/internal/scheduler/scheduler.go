package scheduler

import (
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yourhandle/seo-checker/internal/database"
	"github.com/yourhandle/seo-checker/internal/handlers"
	"github.com/yourhandle/seo-checker/internal/models"
	"github.com/yourhandle/seo-checker/internal/repository"
	"gorm.io/gorm"
)

type Scheduler struct {
	urlRepo       repository.URLRepository
	auditRepo     repository.AuditRepository
	db            *gorm.DB
	jobChan       chan<- handlers.AuditJob
	interval      time.Duration
	retentionDays int
	lastPrune     time.Time
	ticker        *time.Ticker
	done          chan struct{}
	stopOnce      sync.Once
}

func New(urlRepo repository.URLRepository, auditRepo repository.AuditRepository, db *gorm.DB, jobChan chan<- handlers.AuditJob, interval time.Duration) *Scheduler {
	return &Scheduler{
		urlRepo:   urlRepo,
		auditRepo: auditRepo,
		db:        db,
		jobChan:   jobChan,
		interval:  interval,
		done:      make(chan struct{}),
	}
}

// SetRetentionDays enables periodic pruning of raw_json on audit runs older
// than the given number of days. Set before Start; runs at most once a day.
func (s *Scheduler) SetRetentionDays(days int) {
	s.retentionDays = days
}

func (s *Scheduler) Start() {
	s.ticker = time.NewTicker(s.interval)
	go func() {
		for {
			select {
			case <-s.ticker.C:
				s.Tick()
			case <-s.done:
				s.ticker.Stop()
				return
			}
		}
	}()
}

func (s *Scheduler) Stop() {
	s.stopOnce.Do(func() {
		close(s.done)
	})
}

func (s *Scheduler) Tick() {
	if s.db == nil {
		return
	}

	urls, err := s.urlRepo.ListActive()
	if err != nil {
		log.Printf("scheduler: failed to fetch URLs: %v", err)
		return
	}

	// Fetch active runs (pending/running) to prevent double scheduling. A URL
	// is only skipped once *both* strategies are already queued or running, so
	// a pending mobile run doesn't starve the desktop one (and vice versa).
	activeRuns, err := s.auditRepo.ListActive()
	if err != nil {
		log.Printf("scheduler: failed to fetch active audit runs: %v", err)
		return
	}

	activeMap := make(map[string]bool)
	for _, r := range activeRuns {
		activeMap[activeKey(r.URLID, r.Strategy)] = true
	}

	now := time.Now()
	for _, u := range urls {

		due := false
		if u.LastAuditAt == nil {
			due = true
		} else {
			nextCheck := u.LastAuditAt.Add(time.Duration(u.CheckIntervalMinutes) * time.Minute)
			if nextCheck.Before(now) || nextCheck.Equal(now) {
				due = true
			}
		}

		if due {
			for _, strategy := range handlers.AuditStrategies {
				if activeMap[activeKey(u.ID, strategy)] {
					continue // already queued/running for this strategy
				}
				s.enqueueJob(u, strategy)
			}
		}
	}

	s.pruneIfDue(now)
}

// activeKey uniquely identifies an in-flight slot per (url, strategy).
func activeKey(urlID uuid.UUID, strategy string) string {
	if strategy == "" {
		strategy = "mobile"
	}
	return urlID.String() + "|" + strategy
}

const pruneCheckInterval = 24 * time.Hour

// pruneIfDue drops raw_json on audit runs older than retentionDays. It runs at
// most once per day to keep the database size bounded without hammering the DB.
func (s *Scheduler) pruneIfDue(now time.Time) {
	if s.retentionDays <= 0 {
		return
	}
	if !s.lastPrune.IsZero() && now.Sub(s.lastPrune) < pruneCheckInterval {
		return
	}
	s.lastPrune = now
	cutoff := now.Add(-time.Duration(s.retentionDays) * 24 * time.Hour)
	n, err := database.PruneOldRawJSON(s.db, cutoff)
	if err != nil {
		log.Printf("scheduler: prune old raw json: %v", err)
		return
	}
	if n > 0 {
		log.Printf("scheduler: pruned raw_json from %d audit run(s)", n)
	}
}

func (s *Scheduler) enqueueJob(u models.URL, strategy string) {
	// Create pending AuditRun record
	auditRun := models.AuditRun{
		ID:          uuid.New(),
		URLID:       u.ID,
		TriggeredAt: time.Now(),
		Strategy:    strategy,
		Status:      "pending",
		Source:      "api", // "api" means scheduled/system triggered
	}

	if err := s.auditRepo.Create(&auditRun); err != nil {
		// A concurrent manual trigger may have already created an in-flight
		// run; the DB constraint decided, so just skip silently.
		if database.IsUniqueViolation(err) {
			log.Printf("scheduler: skipped %s, in-flight audit already exists (%s)", u.URL, u.ID)
			return
		}
		log.Printf("scheduler: failed to create audit run record: %v", err)
		return
	}

	select {
	case s.jobChan <- handlers.AuditJob{
		AuditRunID: auditRun.ID,
		URLID:      u.ID,
		URL:        u.URL,
		Strategy:   auditRun.Strategy,
	}:
		// Successfully enqueued
		log.Printf("scheduler: enqueued scheduled job for URL %s (%s)", u.URL, u.ID)
	default:
		// Job queue is full, mark job as failed
		log.Printf("scheduler: job channel is full, marking job %s as failed", auditRun.ID)
		errMsg := "Queue is full"
		s.auditRepo.Update(auditRun.ID, models.AuditRun{
			Status:       "failed",
			ErrorMessage: &errMsg,
		})
	}
}
