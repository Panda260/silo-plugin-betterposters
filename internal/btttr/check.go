package btttr

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"
)

// ErrUnavailable means btttr.cc could not be reached or answered with a server
// error, so nothing is known about the title.
var ErrUnavailable = errors.New("btttr.cc unavailable")

// Checker asks btttr.cc whether it has a styled poster for a URL. btttr.cc
// answers a title it does not know with a redirect to a plain poster; Checker
// treats that, and a 404, as "no poster". Answers are cached so a library
// refresh does not ask twice for the same URL.
type Checker struct {
	client *http.Client
	ttl    time.Duration

	mu    sync.Mutex
	cache map[string]checkEntry
}

type checkEntry struct {
	found   bool
	expires time.Time
}

// NewChecker returns a Checker with a short per-request timeout.
func NewChecker() *Checker {
	return &Checker{
		client: &http.Client{
			Timeout: 20 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		ttl:   6 * time.Hour,
		cache: map[string]checkEntry{},
	}
}

// Has reports whether btttr.cc serves a styled poster at posterURL.
func (c *Checker) Has(ctx context.Context, posterURL string) (bool, error) {
	now := time.Now()
	c.mu.Lock()
	if e, ok := c.cache[posterURL]; ok && now.Before(e.expires) {
		c.mu.Unlock()
		return e.found, nil
	}
	c.mu.Unlock()

	found, err := c.fetch(ctx, posterURL)
	if err != nil {
		return false, err
	}

	c.mu.Lock()
	if len(c.cache) > 50000 {
		c.cache = map[string]checkEntry{}
	}
	c.cache[posterURL] = checkEntry{found: found, expires: now.Add(c.ttl)}
	c.mu.Unlock()
	return found, nil
}

func (c *Checker) fetch(ctx context.Context, posterURL string) (bool, error) {
	// btttr.cc does not answer HEAD reliably, so this is a GET whose body is
	// discarded unread.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, posterURL, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("User-Agent", "silo-plugin-metadata-betterposters")
	resp, err := c.client.Do(req)
	if err != nil {
		return false, errors.Join(ErrUnavailable, err)
	}
	resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusOK:
		return true, nil
	case resp.StatusCode == http.StatusTooManyRequests:
		return false, ErrUnavailable
	case resp.StatusCode >= 300 && resp.StatusCode < 500:
		return false, nil
	default:
		return false, ErrUnavailable
	}
}
