package siloapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestClient(t *testing.T) {
	limited := false
	var locked []int
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v2/admin/catalog/items", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sa_key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if !limited { // the first call is rate limited and must be repeated
			limited = true
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		if r.URL.Query().Get("cursor") == "" {
			w.Write([]byte(`{"items":[{"content_id":"a","type":"movie"}],"page":{"has_more":true,"next_cursor":"n"}}`))
			return
		}
		w.Write([]byte(`{"items":[{"content_id":"b","type":"movie"}],"page":{"has_more":false}}`))
	})
	mux.HandleFunc("GET /api/v2/profiles", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"items":[{"id":"kid"},{"id":"main","is_primary":true}]}`))
	})
	mux.HandleFunc("GET /api/v2/catalog/items/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Profile-Id") != "main" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		w.Write([]byte(`{"locked_fields":[1,14]}`))
	})
	mux.HandleFunc("PATCH /api/v2/admin/items/{id}/metadata", func(w http.ResponseWriter, r *http.Request) {
		var in map[string][]int
		json.NewDecoder(r.Body).Decode(&in)
		locked = in["locked_fields"]
		w.Write([]byte(`{}`))
	})
	mux.HandleFunc("GET /api/v2/libraries", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://example.invalid/", http.StatusFound)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	ctx := context.Background()
	c := New(srv.URL+"/", "sa_key")

	items, err := c.Items(ctx, "1", "movie")
	if err != nil || len(items) != 2 || items[1].ID != "b" {
		t.Fatalf("Items = %v, %v", items, err)
	}
	if l, err := c.LockedFields(ctx, "a"); err != nil || !slices.Equal(l, []int{1, 14}) {
		t.Fatalf("LockedFields = %v, %v", l, err)
	}
	if err := c.SetLockedFields(ctx, "a", nil); err != nil || locked == nil || len(locked) != 0 {
		t.Fatalf("SetLockedFields sent %v, %v; want an empty list", locked, err)
	}
	var apiErr *Error
	if _, err := c.Libraries(ctx); !errors.As(err, &apiErr) || apiErr.Status != http.StatusFound {
		t.Fatalf("redirect was followed: %v", err)
	}
}
