// Package siloapi is a small client for the Silo admin API calls the plugin
// needs: libraries, their metadata provider chains, and item posters.
package siloapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Numbers Silo uses in an item's locked_fields.
const (
	LockImages = 10 // every image of the item
	LockPoster = 14 // the poster only
)

// Error is a non-2xx answer from Silo.
type Error struct {
	Status int
	Detail string
}

func (e *Error) Error() string {
	if e.Detail == "" {
		return fmt.Sprintf("Silo answered %d", e.Status)
	}
	return fmt.Sprintf("Silo answered %d: %s", e.Status, e.Detail)
}

// Client calls the Silo API with an administrator's API key.
type Client struct {
	base string
	key  string
	http *http.Client

	mu      sync.Mutex
	profile string
}

// New returns a client for the Silo server at base.
func New(base, key string) *Client {
	return &Client{
		base: strings.TrimRight(base, "/"),
		key:  key,
		http: &http.Client{
			Timeout: 90 * time.Second,
			// The key must never follow a redirect to another address.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// Library is one Silo library.
type Library struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Language string `json:"metadata_language"`
}

// ChainEntry is one provider in a library's chain.
type ChainEntry struct {
	InstallationID string `json:"plugin_installation_id"`
	CapabilityID   string `json:"capability_id"`
	Priority       int    `json:"priority"`
	Enabled        bool   `json:"enabled"`
	Local          bool   `json:"local"`
}

// ChainLevel is the provider chain of one content level, such as "movie".
type ChainLevel struct {
	Level   string       `json:"content_level"`
	Entries []ChainEntry `json:"entries"`
}

// Item is a movie or series.
type Item struct {
	ID     string `json:"content_id"`
	Type   string `json:"type"`
	Title  string `json:"title"`
	IMDbID string `json:"imdb_id"`
	TMDBID string `json:"tmdb_id"`
}

type page struct {
	HasMore bool   `json:"has_more"`
	Next    string `json:"next_cursor"`
}

// Libraries lists every library.
func (c *Client) Libraries(ctx context.Context) ([]Library, error) {
	var out struct {
		Items []Library `json:"items"`
	}
	err := c.do(ctx, http.MethodGet, "/libraries", nil, &out)
	return out.Items, err
}

// Providers returns a library's own provider chain; empty when it follows the
// server defaults.
func (c *Client) Providers(ctx context.Context, libraryID string) ([]ChainLevel, error) {
	var out struct {
		Levels []ChainLevel `json:"levels"`
	}
	err := c.do(ctx, http.MethodGet, "/libraries/"+url.PathEscape(libraryID)+"/providers", nil, &out)
	return out.Levels, err
}

// DefaultProviders returns the chain Silo gives a new library of this type.
func (c *Client) DefaultProviders(ctx context.Context, libraryType string) ([]ChainLevel, error) {
	var out struct {
		Levels []ChainLevel `json:"levels"`
	}
	err := c.do(ctx, http.MethodGet, "/libraries/provider-defaults?library_type="+url.QueryEscape(libraryType), nil, &out)
	return out.Levels, err
}

// SetProviders replaces a library's provider chain.
func (c *Client) SetProviders(ctx context.Context, libraryID string, levels []ChainLevel) error {
	type entry struct {
		InstallationID string `json:"plugin_installation_id"`
		CapabilityID   string `json:"capability_id"`
		Priority       int    `json:"priority"`
		Enabled        bool   `json:"enabled"`
	}
	type level struct {
		Level   string  `json:"content_level"`
		Entries []entry `json:"entries"`
	}
	body := struct {
		Levels []level `json:"levels"`
	}{Levels: []level{}}
	for _, l := range levels {
		out := level{Level: l.Level, Entries: []entry{}}
		for _, e := range l.Entries {
			out.Entries = append(out.Entries, entry{e.InstallationID, e.CapabilityID, e.Priority, e.Enabled})
		}
		body.Levels = append(body.Levels, out)
	}
	return c.do(ctx, http.MethodPut, "/libraries/"+url.PathEscape(libraryID)+"/providers", body, nil)
}

// Items lists every item of one type ("movie" or "series") in a library.
func (c *Client) Items(ctx context.Context, libraryID, itemType string) ([]Item, error) {
	var all []Item
	cursor := ""
	for {
		q := url.Values{"library_id": {libraryID}, "type": {itemType}, "limit": {"200"}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var out struct {
			Items []Item `json:"items"`
			Page  page   `json:"page"`
		}
		if err := c.do(ctx, http.MethodGet, "/admin/catalog/items?"+q.Encode(), nil, &out); err != nil {
			return nil, err
		}
		all = append(all, out.Items...)
		if !out.Page.HasMore || out.Page.Next == "" || out.Page.Next == cursor {
			return all, nil
		}
		cursor = out.Page.Next
	}
}

// LockedFields returns the item's locked metadata fields.
func (c *Client) LockedFields(ctx context.Context, itemID string) ([]int, error) {
	profile, err := c.primaryProfile(ctx)
	if err != nil {
		return nil, err
	}
	var out struct {
		Locked []int `json:"locked_fields"`
	}
	err = c.do(ctx, http.MethodGet, "/catalog/items/"+url.PathEscape(itemID), nil, &out, "X-Profile-Id", profile)
	return out.Locked, err
}

// SetLockedFields replaces the item's locked metadata fields.
func (c *Client) SetLockedFields(ctx context.Context, itemID string, locked []int) error {
	if locked == nil {
		locked = []int{}
	}
	return c.do(ctx, http.MethodPatch, "/admin/items/"+url.PathEscape(itemID)+"/metadata", map[string]any{"locked_fields": locked}, nil)
}

// ApplyPoster makes posterURL the item's poster. Silo locks the poster slot.
func (c *Client) ApplyPoster(ctx context.Context, itemID, posterURL, providerID string) error {
	body := map[string]any{"original_url": posterURL, "type": "poster", "provider_id": providerID}
	return c.do(ctx, http.MethodPost, "/admin/items/"+url.PathEscape(itemID)+"/images/apply", body, nil)
}

func (c *Client) primaryProfile(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.profile != "" {
		return c.profile, nil
	}
	var out struct {
		Items []struct {
			ID      string `json:"id"`
			Primary bool   `json:"is_primary"`
		} `json:"items"`
	}
	if err := c.do(ctx, http.MethodGet, "/profiles", nil, &out); err != nil {
		return "", err
	}
	for _, p := range out.Items {
		if p.Primary {
			c.profile = p.ID
			return p.ID, nil
		}
	}
	return "", fmt.Errorf("the API key's account has no primary profile")
}

// maxRateLimitWaits bounds how often one call waits out a 429.
const maxRateLimitWaits = 5

func (c *Client) do(ctx context.Context, method, path string, body, dest any, headers ...string) error {
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}
	for waits := 0; ; waits++ {
		req, err := http.NewRequestWithContext(ctx, method, c.base+"/api/v2"+path, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "silo-plugin-metadata-betterposters")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		for i := 0; i+1 < len(headers); i += 2 {
			req.Header.Set(headers[i], headers[i+1])
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return fmt.Errorf("Silo is not reachable: %w", err)
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		resp.Body.Close()

		// A 429 was refused before it did anything, so any call may repeat.
		if resp.StatusCode == http.StatusTooManyRequests && waits < maxRateLimitWaits {
			if err := sleep(ctx, retryAfter(resp.Header.Get("Retry-After"))); err != nil {
				return err
			}
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return &Error{Status: resp.StatusCode, Detail: errorDetail(data)}
		}
		if readErr != nil {
			return readErr
		}
		if dest == nil || len(data) == 0 {
			return nil
		}
		return json.Unmarshal(data, dest)
	}
}

func retryAfter(header string) time.Duration {
	if s, err := strconv.Atoi(strings.TrimSpace(header)); err == nil && s > 0 {
		return min(time.Duration(s)*time.Second, time.Minute)
	}
	return 5 * time.Second
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func errorDetail(data []byte) string {
	var e struct {
		Detail  string `json:"detail"`
		Message string `json:"message"`
		Title   string `json:"title"`
	}
	if json.Unmarshal(data, &e) != nil {
		return ""
	}
	for _, s := range []string{e.Detail, e.Message, e.Title} {
		if s != "" {
			return s
		}
	}
	return ""
}
