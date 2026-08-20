package scheduler

import (
	"context"
	"errors"
	"log"
	"strconv"
	"sync"
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/auditpipeline"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/database"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/repository"
	"gorm.io/gorm"
)

type Scheduler struct {
	urlRepo       repository.URLRepository
	db            *gorm.DB
	pipe          *auditpipeline.Pipeline
	interval      time.Duration
	retentionDays int
	lastPrune     time.Time
	ticker        *time.Ticker
	done          chan struct{}
	stopOnce      sync.Once
}

func New(urlRepo repository.URLRepository, db *gorm.DB, pipe *auditpipeline.Pipeline, interval time.Duration) *Scheduler {
	return &Scheduler{
		urlRepo:  urlRepo,
		db:       db,
		pipe:     pipe,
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

	urls, err := s.urlRepo.ListActive()
	if err != nil {
		log.Printf("scheduler: failed to fetch URLs: %v", err)
		return
	}

	now := time.Now()
	for _, u := range urls {
		if !s.due(u, now) {
			continue
		}
		for _, strategy := range auditpipeline.Strategies() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			_, err := s.pipe.Submit(ctx, u.ID, strategy, auditpipeline.SourceScheduled)
			cancel()

			switch {
			case err == nil:
				log.Printf("scheduler: enqueued scheduled audit for %s (%s, %s)", u.URL, u.ID, strategy)
			case errors.Is(err, auditpipeline.ErrInProgress):
				// A concurrent trigger (or a previous tick) already queued an
				// in-flight run for this strategy; the DB constraint decided,
				// so skip silently.
				log.Printf("scheduler: skipped %s (%s, %s), in-flight audit already exists", u.URL, u.ID, strategy)
			case errors.Is(err, auditpipeline.ErrQueueFull):
				log.Printf("scheduler: queue full, %s (%s, %s) rejected", u.URL, u.ID, strategy)
			default:
				log.Printf("scheduler: failed to submit %s (%s, %s): %v", u.URL, u.ID, strategy, err)
			}
		}
	}

	s.pruneIfDue(now)
}

// due reports whether the URL's next scheduled check has arrived. A URL with
// no recorded audit is always due.
func (s *Scheduler) due(u models.URL, now time.Time) bool {
	if u.LastAuditAt == nil {
		return true
	}
	next := u.LastAuditAt.Add(time.Duration(u.CheckIntervalMinutes) * time.Minute)
	return !next.After(now)
}

const pruneCheckInterval = 24 * time.Hour

// pruneIfDue drops raw_json on audit runs older than retentionDays. It runs at
// most once per day to keep the database size bounded without hammering the DB.
func (s *Scheduler) pruneIfDue(now time.Time) {
	if !s.lastPrune.IsZero() && now.Sub(s.lastPrune) < pruneCheckInterval {
		return
	}

	days := s.retentionDays
	var setting models.Setting
	if err := s.db.First(&setting, "key = ?", "retention_days").Error; err == nil {
		if val, parseErr := strconv.Atoi(setting.Value); parseErr == nil {
			days = val
		}
	}

	if days <= 0 {
		return
	}
	s.lastPrune = now
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)
	n, err := database.PruneOldRawJSON(s.db, cutoff)
	if err != nil {
		log.Printf("scheduler: prune old raw json: %v", err)
		return
	}
	if n > 0 {
		log.Printf("scheduler: pruned raw_json from %d audit run(s)", n)
	}
}
