package admin

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/Panda260/silo-plugin-metadata-betterposters/internal/btttr"
	"github.com/Panda260/silo-plugin-metadata-betterposters/internal/siloapi"
)

// Backfill states.
const (
	stateIdle        = "idle"
	stateCounting    = "counting"
	stateRunning     = "running"
	stateDone        = "done"
	stateCanceled    = "canceled"
	stateFailed      = "failed"
	stateInterrupted = "interrupted"
)

const (
	backfillWorkers = 3
	// maxFailuresInRow stops a run that cannot succeed, for example because
	// btttr.cc is down.
	maxFailuresInRow = 20
	// saveInterval is how often progress is stored in Silo. The call also
	// tells Silo the plugin is busy, so it is not stopped as idle.
	saveInterval = 5 * time.Second
	// staleAfter is how old stored progress must be before another plugin
	// process treats that run as dead.
	staleAfter = time.Minute
)

// Progress describes the current or last backfill.
type Progress struct {
	State    string    `json:"state"`
	Total    int       `json:"total"`
	Done     int       `json:"done"`
	Replaced int       `json:"replaced"`
	NoPoster int       `json:"no_poster"`
	Locked   int       `json:"locked"`
	Failed   int       `json:"failed"`
	Current  string    `json:"current,omitempty"`
	Error    string    `json:"error,omitempty"`
	Started  time.Time `json:"started,omitzero"`
	Updated  time.Time `json:"updated,omitzero"`
}

func (p Progress) active() bool { return p.State == stateCounting || p.State == stateRunning }

type api interface {
	Libraries(ctx context.Context) ([]siloapi.Library, error)
	Providers(ctx context.Context, libraryID string) ([]siloapi.ChainLevel, error)
	DefaultProviders(ctx context.Context, libraryType string) ([]siloapi.ChainLevel, error)
	SetProviders(ctx context.Context, libraryID string, levels []siloapi.ChainLevel) error
	Items(ctx context.Context, libraryID, itemType string) ([]siloapi.Item, error)
	LockedFields(ctx context.Context, itemID string) ([]int, error)
	SetLockedFields(ctx context.Context, itemID string, locked []int) error
	ApplyPoster(ctx context.Context, itemID, posterURL, providerID string) error
}

// Posters finds the poster for a title; an empty URL means there is none.
type Posters interface {
	Poster(ctx context.Context, itemType string, ids map[string]string, libraryLang string) (string, error)
}

type job struct {
	silo          api
	posters       Posters
	replaceLocked bool
	save          func(Progress)
	saveEvery     time.Duration
	retryWait     time.Duration
	cancel        context.CancelFunc

	mu          sync.Mutex
	p           Progress
	failuresRow int
}

func (j *job) progress() Progress {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.p
}

func (j *job) update(fn func(*Progress)) {
	j.mu.Lock()
	defer j.mu.Unlock()
	fn(&j.p)
	j.p.Updated = time.Now().UTC()
}

type work struct {
	item siloapi.Item
	lang string
}

func (j *job) run(ctx context.Context, libraries []siloapi.Library) {
	stopSaving := make(chan struct{})
	var saver sync.WaitGroup
	saver.Go(func() {
		t := time.NewTicker(j.saveEvery)
		defer t.Stop()
		for {
			select {
			case <-stopSaving:
				return
			case <-t.C:
				j.update(func(*Progress) {})
				j.save(j.progress())
			}
		}
	})

	err := j.replaceAll(ctx, libraries)

	close(stopSaving)
	saver.Wait()
	j.update(func(p *Progress) {
		p.Current = ""
		switch {
		case err == nil:
			p.State = stateDone
		case errors.Is(err, context.Canceled):
			p.State = stateCanceled
		default:
			p.State, p.Error = stateFailed, err.Error()
		}
	})
	j.save(j.progress())
}

func (j *job) replaceAll(ctx context.Context, libraries []siloapi.Library) error {
	var queue []work
	seen := map[string]bool{}
	for _, lib := range libraries {
		for _, itemType := range posterLevels {
			items, err := j.silo.Items(ctx, lib.ID, itemType)
			if err != nil {
				return fmt.Errorf("list %s: %w", lib.Name, err)
			}
			for _, it := range items {
				if !seen[it.ID] { // an item can be in several libraries
					seen[it.ID] = true
					queue = append(queue, work{it, lib.Language})
				}
			}
			j.update(func(p *Progress) { p.Total = len(queue) })
		}
	}
	j.update(func(p *Progress) { p.State = stateRunning })

	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	next := make(chan work)
	var workers sync.WaitGroup
	for range backfillWorkers {
		workers.Go(func() {
			for w := range next {
				if ctx.Err() != nil {
					continue
				}
				j.update(func(p *Progress) { p.Current = w.item.Title })
				result, err := j.replace(ctx, w)
				if ctx.Err() != nil && err != nil {
					continue // canceled halfway; not a failure of this title
				}
				if err := j.count(result, err); err != nil {
					stop(err)
				}
			}
		})
	}
feed:
	for _, w := range queue {
		select {
		case next <- w:
		case <-ctx.Done():
			break feed
		}
	}
	close(next)
	workers.Wait()
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	return nil
}

type outcome int

const (
	replaced outcome = iota
	noPoster
	locked
)

// count records one finished title. It returns an error when the run should
// stop.
func (j *job) count(o outcome, err error) error {
	var abort error
	j.update(func(p *Progress) {
		p.Done++
		if err != nil {
			p.Failed++
			p.Error = err.Error()
			j.failuresRow++
			var apiErr *siloapi.Error
			if errors.As(err, &apiErr) && (apiErr.Status == 401 || apiErr.Status == 403) {
				abort = err
			} else if j.failuresRow >= maxFailuresInRow {
				abort = fmt.Errorf("stopped after %d failures in a row: %w", j.failuresRow, err)
			}
			return
		}
		j.failuresRow = 0
		switch o {
		case replaced:
			p.Replaced++
		case noPoster:
			p.NoPoster++
		case locked:
			p.Locked++
		}
	})
	return abort
}

// replace gives one title its btttr.cc poster. Silo locks a poster set this
// way; unless it was locked before, the lock is taken off again so later
// refreshes can update the poster.
func (j *job) replace(ctx context.Context, w work) (outcome, error) {
	ids := map[string]string{"imdb": w.item.IMDbID, "tmdb": w.item.TMDBID}
	posterURL, err := j.findPoster(ctx, w, ids)
	if err != nil {
		return 0, err
	}
	if posterURL == "" {
		return noPoster, nil
	}

	before, err := j.silo.LockedFields(ctx, w.item.ID)
	if err != nil {
		return 0, err
	}
	wasLocked := slices.Contains(before, siloapi.LockPoster)
	if (wasLocked || slices.Contains(before, siloapi.LockImages)) && !j.replaceLocked {
		return locked, nil
	}

	// From here on the title is finished even if the run is canceled, so no
	// poster is left with a lock nobody asked for.
	ctx = context.WithoutCancel(ctx)
	if err := j.silo.ApplyPoster(ctx, w.item.ID, posterURL, CapabilityID); err != nil {
		return 0, err
	}
	if wasLocked {
		return replaced, nil
	}
	after, err := j.silo.LockedFields(ctx, w.item.ID)
	if err != nil {
		return 0, fmt.Errorf("poster set, but its lock could not be removed: %w", err)
	}
	// Only write the list back when it shows the new lock: then it is known
	// to be complete, and no other lock can get lost.
	if i := slices.Index(after, siloapi.LockPoster); i >= 0 {
		if err := j.silo.SetLockedFields(ctx, w.item.ID, slices.Delete(after, i, i+1)); err != nil {
			return 0, fmt.Errorf("poster set, but its lock could not be removed: %w", err)
		}
	}
	return replaced, nil
}

func (j *job) findPoster(ctx context.Context, w work, ids map[string]string) (string, error) {
	for attempt := 1; ; attempt++ {
		u, err := j.posters.Poster(ctx, w.item.Type, ids, w.lang)
		if err == nil || !errors.Is(err, btttr.ErrUnavailable) || attempt == 3 {
			return u, err
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Duration(attempt) * j.retryWait):
		}
	}
}
