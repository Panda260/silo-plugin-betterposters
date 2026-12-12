package btttr

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestChecker(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(http.StatusOK)
		case "/redirect":
			http.Redirect(w, r, "/ok", http.StatusFound)
		case "/busy":
			w.WriteHeader(http.StatusTooManyRequests)
		case "/down":
			w.WriteHeader(http.StatusBadGateway)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewChecker()
	ctx := context.Background()

	for path, want := range map[string]bool{"/ok": true, "/redirect": false, "/missing": false} {
		got, err := c.Has(ctx, srv.URL+path)
		if err != nil || got != want {
			t.Fatalf("Has(%s) = %v, %v; want %v, nil", path, got, err, want)
		}
	}
	for _, path := range []string{"/busy", "/down"} {
		if _, err := c.Has(ctx, srv.URL+path); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("Has(%s) err = %v, want ErrUnavailable", path, err)
		}
	}

	before := hits.Load()
	if _, err := c.Has(ctx, srv.URL+"/ok"); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != before {
		t.Fatalf("cached answer was fetched again")
	}
}
