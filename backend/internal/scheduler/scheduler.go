package scheduler

import (
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yourhandle/seo-checker/internal/database"
	"github.com/yourhandle/seo-checker/internal/handlers"
	"github.com/yourhandle/seo-checker/internal/models"
	"gorm.io/gorm"
)

type Scheduler struct {
	db            *gorm.DB
	jobChan       chan<- handlers.AuditJob
	interval      time.Duration
	retentionDays int
	lastPrune     time.Time
	ticker        *time.Ticker
	done          chan struct{}
	stopOnce      sync.Once
}

func New(db *gorm.DB, jobChan chan<- handlers.AuditJob, interval time.Duration) *Scheduler {
	return &Scheduler{
		db:       db,
		jobChan:  jobChan,
		interval: interval,
		done:     make(chan struct{}),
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

	var urls []models.URL
	if err := s.db.Where("is_active = ? AND check_interval_minutes > 0", true).Find(&urls).Error; err != nil {
		log.Printf("scheduler: failed to fetch URLs: %v", err)
		return
	}

	// Fetch active runs (pending/running) to prevent double scheduling
	var activeRuns []models.AuditRun
	if err := s.db.Where("status IN ?", []string{"pending", "running"}).Find(&activeRuns).Error; err != nil {
		log.Printf("scheduler: failed to fetch active audit runs: %v", err)
		return
	}

	activeMap := make(map[uuid.UUID]bool)
	for _, r := range activeRuns {
		activeMap[r.URLID] = true
	}

	now := time.Now()
	for _, u := range urls {
		if activeMap[u.ID] {
			continue // skip, already in queue/running
		}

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
			s.enqueueJob(u)
		}
	}

	s.pruneIfDue(now)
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

func (s *Scheduler) enqueueJob(u models.URL) {
	// Create pending AuditRun record
	auditRun := models.AuditRun{
		ID:          uuid.New(),
		URLID:       u.ID,
		TriggeredAt: time.Now(),
		Status:      "pending",
		Source:      "api", // "api" means scheduled/system triggered
	}

	if err := s.db.Create(&auditRun).Error; err != nil {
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
	}:
		// Successfully enqueued
		log.Printf("scheduler: enqueued scheduled job for URL %s (%s)", u.URL, u.ID)
	default:
		// Job queue is full, mark job as failed
		log.Printf("scheduler: job channel is full, marking job %s as failed", auditRun.ID)
		errMsg := "Queue is full"
		s.db.Model(&models.AuditRun{}).Where("id = ?", auditRun.ID).Updates(models.AuditRun{
			Status:       "failed",
			ErrorMessage: &errMsg,
		})
	}
}
