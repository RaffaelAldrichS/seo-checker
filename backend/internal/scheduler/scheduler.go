package scheduler

import (
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yourhandle/seo-checker/internal/handlers"
	"github.com/yourhandle/seo-checker/internal/models"
	"gorm.io/gorm"
)

type Scheduler struct {
	db       *gorm.DB
	jobChan  chan<- handlers.AuditJob
	interval time.Duration
	ticker   *time.Ticker
	done     chan struct{}
	stopOnce sync.Once
}

func New(db *gorm.DB, jobChan chan<- handlers.AuditJob, interval time.Duration) *Scheduler {
	return &Scheduler{
		db:       db,
		jobChan:  jobChan,
		interval: interval,
		done:     make(chan struct{}),
	}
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
