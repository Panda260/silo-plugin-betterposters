package admin

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/Panda260/silo-plugin-metadata-betterposters/internal/siloapi"
)

type fakeSilo struct {
	mu       sync.Mutex
	libs     []siloapi.Library
	chains   map[string][]siloapi.ChainLevel
	items    map[string][]siloapi.Item
	locks    map[string][]int
	applied  map[string]string
	applyErr error
	gate     chan struct{} // when set, ApplyPoster waits for it
}

func (f *fakeSilo) Libraries(context.Context) ([]siloapi.Library, error) { return f.libs, nil }
func (f *fakeSilo) Providers(_ context.Context, id string) ([]siloapi.ChainLevel, error) {
	return f.chains[id], nil
}
func (f *fakeSilo) DefaultProviders(_ context.Context, t string) ([]siloapi.ChainLevel, error) {
	if t == "movies" {
		return []siloapi.ChainLevel{{Level: "movie", Entries: []siloapi.ChainEntry{ours(0, true), other("tmdb", 1)}}}, nil
	}
	return []siloapi.ChainLevel{{Level: "audiobook"}}, nil
}
func (f *fakeSilo) SetProviders(_ context.Context, id string, l []siloapi.ChainLevel) error {
	f.chains[id] = l
	return nil
}
func (f *fakeSilo) Items(_ context.Context, id, t string) ([]siloapi.Item, error) {
	return f.items[id+"/"+t], nil
}
func (f *fakeSilo) LockedFields(_ context.Context, id string) ([]int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.locks[id]), nil
}
func (f *fakeSilo) SetLockedFields(_ context.Context, id string, l []int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.locks[id] = l
	return nil
}
func (f *fakeSilo) ApplyPoster(ctx context.Context, id, u, _ string) error {
	if f.gate != nil {
		<-f.gate
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.applyErr != nil {
		return f.applyErr
	}
	f.applied[id] = u
	if !slices.Contains(f.locks[id], siloapi.LockPoster) {
		f.locks[id] = append(f.locks[id], siloapi.LockPoster)
	}
	return nil
}

type fakeHost struct {
	mu    sync.Mutex
	state []byte
}

func (h *fakeHost) BaseURL(context.Context) (string, error)        { return "http://silo", nil }
func (h *fakeHost) InstallationID(context.Context) (string, error) { return "7", nil }
func (h *fakeHost) ReadState(context.Context, string) ([]byte, bool, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state, h.state != nil, nil
}
func (h *fakeHost) WriteState(_ context.Context, _ string, v []byte) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.state = v
	return nil
}

type fakePosters struct{}

func (fakePosters) Poster(_ context.Context, _ string, ids map[string]string, lang string) (string, error) {
	if ids["imdb"] == "" {
		return "", nil
	}
	return "https://btttr.cc/" + ids["imdb"] + "?lang=" + lang, nil
}

func ours(prio int, on bool) siloapi.ChainEntry {
	return siloapi.ChainEntry{InstallationID: "7", CapabilityID: CapabilityID, Priority: prio, Enabled: on}
}
func other(id string, prio int) siloapi.ChainEntry {
	return siloapi.ChainEntry{InstallationID: "1", CapabilityID: id, Priority: prio, Enabled: true}
}

func newServer(t *testing.T, f *fakeSilo) (*Server, *fakeHost) {
	t.Helper()
	if f.chains == nil {
		f.chains = map[string][]siloapi.ChainLevel{}
	}
	if f.locks == nil {
		f.locks = map[string][]int{}
	}
	f.applied = map[string]string{}
	h := &fakeHost{}
	s := New(h, fakePosters{})
	s.newAPI = func(string, string) api { return f }
	v, _ := structpb.NewStruct(map[string]any{"api_key": "sa_test"})
	s.Configure([]*pluginv1.ConfigEntry{{Key: ConfigKey, Value: v}})
	return s, h
}

func do(t *testing.T, s *Server, method, path, body string, dest any) int32 {
	t.Helper()
	resp, err := s.Handle(context.Background(), &pluginv1.HandleHTTPRequest{Method: method, Path: path, Body: []byte(body),
		Headers: map[string]string{"X-Silo-User-Role": "admin", "Content-Type": "application/json"}})
	if err != nil {
		t.Fatal(err)
	}
	if dest != nil {
		if err := json.Unmarshal(resp.GetBody(), dest); err != nil {
			t.Fatalf("%s: %v", resp.GetBody(), err)
		}
	}
	return resp.GetStatusCode()
}

func waitDone(t *testing.T, s *Server) Progress {
	t.Helper()
	for range 500 {
		var p Progress
		do(t, s, "GET", "/api/progress", "", &p)
		if !p.active() {
			return p
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("backfill did not finish")
	return Progress{}
}

func TestBackfill(t *testing.T) {
	f := &fakeSilo{
		libs: []siloapi.Library{{ID: "1", Name: "Movies", Type: "movies", Language: "de"}, {ID: "2", Name: "Off", Type: "movies"}, {ID: "3", Name: "4K", Type: "movies"}, {ID: "4", Name: "Books", Type: "audiobooks"}},
		chains: map[string][]siloapi.ChainLevel{
			"2": {{Level: "movie", Entries: []siloapi.ChainEntry{ours(0, false), other("tmdb", 1)}}},
		},
		items: map[string][]siloapi.Item{
			"1/movie": {{ID: "a", IMDbID: "tt1"}, {ID: "b"}, {ID: "c", IMDbID: "tt3"}, {ID: "d", IMDbID: "tt4"}},
			"2/movie": {{ID: "off", IMDbID: "tt9"}},
			"3/movie": {{ID: "a", IMDbID: "tt1"}},
		},
		locks: map[string][]int{"a": {1}, "c": {siloapi.LockPoster}, "d": {siloapi.LockImages}},
	}
	s, h := newServer(t, f)
	if code := do(t, s, "POST", "/api/backfill/start", `{}`, nil); code != 202 {
		t.Fatalf("start = %d", code)
	}
	p := waitDone(t, s)
	if p.State != stateDone || p.Total != 4 || p.Done != 4 || p.Replaced != 1 || p.NoPoster != 1 || p.Locked != 2 {
		t.Fatalf("progress = %+v", p)
	}
	if len(f.applied) != 1 || f.applied["a"] != "https://btttr.cc/tt1?lang=de" {
		t.Fatalf("applied = %v", f.applied)
	}
	if !slices.Equal(f.locks["a"], []int{1}) {
		t.Fatalf("locks of a = %v, want the original ones", f.locks["a"])
	}

	// A new process shows the last result.
	fresh, _ := newServer(t, f)
	fresh.host = h
	time.Sleep(20 * time.Millisecond)
	if got := fresh.progress(context.Background()); got.State != stateDone || got.Replaced != 1 {
		t.Fatalf("stored progress = %+v", got)
	}

	do(t, s, "POST", "/api/backfill/start", `{"replace_locked":true}`, nil)
	if p := waitDone(t, s); p.Replaced != 3 || p.Locked != 0 {
		t.Fatalf("with locked: %+v", p)
	}
	if !slices.Equal(f.locks["c"], []int{siloapi.LockPoster}) || !slices.Equal(f.locks["d"], []int{siloapi.LockImages}) {
		t.Fatalf("locks changed: %v", f.locks)
	}
}

func manyItems(n int) map[string][]siloapi.Item {
	var items []siloapi.Item
	for i := range n {
		items = append(items, siloapi.Item{ID: string(rune('A' + i)), IMDbID: "tt1"})
	}
	return map[string][]siloapi.Item{"1/movie": items}
}

func TestBackfillStops(t *testing.T) {
	libs := []siloapi.Library{{ID: "1", Name: "Movies", Type: "movies"}}

	s, _ := newServer(t, &fakeSilo{libs: libs, items: manyItems(50), applyErr: errors.New("boom")})
	do(t, s, "POST", "/api/backfill/start", `{}`, nil)
	if p := waitDone(t, s); p.State != stateFailed || p.Done >= 50 {
		t.Fatalf("after repeated failures: %+v", p)
	}

	f := &fakeSilo{libs: libs, items: manyItems(50), gate: make(chan struct{})}
	s, _ = newServer(t, f)
	do(t, s, "POST", "/api/backfill/start", `{}`, nil)
	if code := do(t, s, "POST", "/api/backfill/start", `{}`, nil); code != 409 {
		t.Fatalf("second start = %d, want 409", code)
	}
	time.Sleep(20 * time.Millisecond)
	do(t, s, "POST", "/api/backfill/cancel", `{}`, nil)
	close(f.gate)
	if p := waitDone(t, s); p.State != stateCanceled || p.Failed != 0 {
		t.Fatalf("after cancel: %+v", p)
	}
	for id, l := range f.locks {
		if len(l) != 0 {
			t.Fatalf("%s left locked: %v", id, l)
		}
	}
}

func TestInterruptedRun(t *testing.T) {
	s, h := newServer(t, &fakeSilo{})
	h.state, _ = json.Marshal(Progress{State: stateRunning, Total: 10, Done: 4, Updated: time.Now().Add(-time.Hour)})
	if p := s.progress(context.Background()); p.State != stateInterrupted || p.Done != 4 {
		t.Fatalf("progress = %+v", p)
	}
}

func TestLibraryToggle(t *testing.T) {
	local := siloapi.ChainEntry{InstallationID: "0", CapabilityID: "nfo", Enabled: true, Local: true}
	f := &fakeSilo{
		libs: []siloapi.Library{{ID: "1", Name: "Movies", Type: "movies"}, {ID: "2", Name: "Default", Type: "movies"}},
		chains: map[string][]siloapi.ChainLevel{"1": {
			{Level: "movie", Entries: []siloapi.ChainEntry{local, other("tmdb", 1), ours(2, true)}},
			{Level: "season", Entries: []siloapi.ChainEntry{other("tmdb", 5)}},
		}},
	}
	s, _ := newServer(t, f)
	var out struct{ Libraries []libraryView }
	do(t, s, "GET", "/api/libraries", "", &out)
	if l := out.Libraries; len(l) != 2 || !l[0].Enabled || l[0].First || !l[1].Enabled || !l[1].First {
		t.Fatalf("libraries = %+v", l)
	}
	do(t, s, "POST", "/api/libraries", `{"id":"1","enabled":false}`, &out)
	if out.Libraries[0].Enabled || !out.Libraries[1].Enabled {
		t.Fatalf("after off: %+v", out.Libraries)
	}
	do(t, s, "POST", "/api/libraries", `{"id":"1","enabled":true}`, &out)
	if !out.Libraries[0].Enabled || !out.Libraries[0].First {
		t.Fatalf("after on: %+v", out.Libraries)
	}
	var order []string
	for _, e := range f.chains["1"][0].Entries {
		order = append(order, e.CapabilityID)
	}
	if !slices.Equal(order, []string{"nfo", CapabilityID, "tmdb"}) || f.chains["1"][1].Entries[0].Priority != 5 {
		t.Fatalf("chain = %+v", f.chains["1"])
	}
	// A library on server defaults can be switched off too.
	do(t, s, "POST", "/api/libraries", `{"id":"2","enabled":false}`, &out)
	if out.Libraries[1].Enabled || len(f.chains["2"][0].Entries) != 2 {
		t.Fatalf("default library: %+v %+v", out.Libraries[1], f.chains["2"])
	}
}

func TestAccess(t *testing.T) {
	s, _ := newServer(t, &fakeSilo{})
	for _, h := range []map[string]string{{}, {"X-Silo-User-Role": "user"}} {
		if r, _ := s.Handle(context.Background(), &pluginv1.HandleHTTPRequest{Method: "GET", Path: "/manage", Headers: h}); r.GetStatusCode() != 403 {
			t.Fatalf("%v got %d", h, r.GetStatusCode())
		}
	}
	s.Configure(nil)
	if code := do(t, s, "GET", "/api/libraries", "", nil); code != 409 {
		t.Fatalf("without key = %d", code)
	}
}
