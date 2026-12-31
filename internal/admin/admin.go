// Package admin serves the plugin's page in Silo's admin area: switching
// BetterPosters on or off per library, and replacing all existing posters.
package admin

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"

	"github.com/Panda260/silo-plugin-metadata-betterposters/internal/siloapi"
)

const (
	// CapabilityID is the metadata provider's ID in library provider chains.
	CapabilityID = "betterposters"
	// ConfigKey is the global config section that holds the API key.
	ConfigKey = "silo"

	stateKey = "backfill"
)

//go:embed web
var webFiles embed.FS

// Host is what the page needs from the Silo host.
type Host interface {
	// BaseURL is Silo's own address as seen from the plugin.
	BaseURL(ctx context.Context) (string, error)
	// InstallationID is this plugin's installation ID.
	InstallationID(ctx context.Context) (string, error)
	ReadState(ctx context.Context, key string) ([]byte, bool, error)
	WriteState(ctx context.Context, key string, value []byte) error
}

// Server answers the plugin's HTTP routes.
type Server struct {
	pluginv1.UnimplementedHttpRoutesServer

	host    Host
	posters Posters
	newAPI  func(base, key string) api

	mu  sync.Mutex
	key string
	job *job
}

// New returns the page's server.
func New(host Host, posters Posters) *Server {
	return &Server{host: host, posters: posters, newAPI: func(base, key string) api { return siloapi.New(base, key) }}
}

// Configure reads the API key from the plugin's saved settings.
func (s *Server) Configure(entries []*pluginv1.ConfigEntry) {
	key := ""
	for _, e := range entries {
		if e.GetKey() == ConfigKey && e.GetValue() != nil {
			key, _ = e.GetValue().AsMap()["api_key"].(string)
		}
	}
	s.mu.Lock()
	s.key = strings.TrimSpace(key)
	s.mu.Unlock()
}

var errNoKey = errors.New("no API key")

func (s *Server) silo(ctx context.Context) (api, error) {
	s.mu.Lock()
	key := s.key
	s.mu.Unlock()
	if key == "" {
		return nil, errNoKey
	}
	base, err := s.host.BaseURL(ctx)
	if err != nil {
		return nil, err
	}
	return s.newAPI(base, key), nil
}

// Handle serves the page and its JSON calls. Silo only lets administrators
// reach these routes; the role is checked again here.
func (s *Server) Handle(ctx context.Context, req *pluginv1.HandleHTTPRequest) (*pluginv1.HandleHTTPResponse, error) {
	if header(req, "X-Silo-User-Role") != "admin" {
		return fail(http.StatusForbidden, "Administrators only."), nil
	}
	if req.GetMethod() == http.MethodPost && !strings.HasPrefix(header(req, "Content-Type"), "application/json") {
		return fail(http.StatusUnsupportedMediaType, "JSON only."), nil
	}
	switch req.GetMethod() + " " + req.GetPath() {
	case "GET /manage":
		return file("index.html", "text/html; charset=utf-8"), nil
	case "GET /manage.js":
		return file("manage.js", "text/javascript; charset=utf-8"), nil
	case "GET /manage.css":
		return file("manage.css", "text/css; charset=utf-8"), nil
	case "GET /api/progress":
		return reply(http.StatusOK, s.progress(ctx)), nil
	case "GET /api/libraries":
		return s.getLibraries(ctx), nil
	case "POST /api/libraries":
		return s.setLibrary(ctx, req.GetBody()), nil
	case "POST /api/backfill/start":
		return s.start(ctx, req.GetBody()), nil
	case "POST /api/backfill/cancel":
		return s.stop(ctx), nil
	}
	return fail(http.StatusNotFound, "Not found."), nil
}

type libraryView struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	First   bool   `json:"first"`

	library siloapi.Library
	chain   []siloapi.ChainLevel
}

// libraries lists the movie and series libraries with their state.
func (s *Server) libraries(ctx context.Context, silo api) ([]libraryView, error) {
	libs, err := silo.Libraries(ctx)
	if err != nil {
		return nil, err
	}
	defaults := map[string][]siloapi.ChainLevel{}
	views := []libraryView{}
	for _, lib := range libs {
		if _, ok := defaults[lib.Type]; !ok {
			if defaults[lib.Type], err = silo.DefaultProviders(ctx, lib.Type); err != nil {
				return nil, err
			}
		}
		if relevant, _, _ := chainState(defaults[lib.Type]); !relevant {
			continue // music, books, ...
		}
		own, err := silo.Providers(ctx, lib.ID)
		if err != nil {
			return nil, err
		}
		v := libraryView{ID: lib.ID, Name: lib.Name, library: lib, chain: effectiveChain(own, defaults[lib.Type])}
		_, v.Enabled, v.First = chainState(v.chain)
		views = append(views, v)
	}
	return views, nil
}

func (s *Server) getLibraries(ctx context.Context) *pluginv1.HandleHTTPResponse {
	silo, err := s.silo(ctx)
	if err != nil {
		return failWith(err)
	}
	views, err := s.libraries(ctx, silo)
	if err != nil {
		return failWith(err)
	}
	return reply(http.StatusOK, map[string]any{"libraries": views})
}

func (s *Server) setLibrary(ctx context.Context, body []byte) *pluginv1.HandleHTTPResponse {
	var in struct {
		ID      string `json:"id"`
		Enabled bool   `json:"enabled"`
	}
	if json.Unmarshal(body, &in) != nil || in.ID == "" {
		return fail(http.StatusBadRequest, "Invalid request.")
	}
	silo, err := s.silo(ctx)
	if err != nil {
		return failWith(err)
	}
	views, err := s.libraries(ctx, silo)
	if err != nil {
		return failWith(err)
	}
	for _, v := range views {
		if v.ID != in.ID {
			continue
		}
		installation, err := s.host.InstallationID(ctx)
		if err != nil {
			return failWith(err)
		}
		if err := silo.SetProviders(ctx, v.ID, withPlugin(v.chain, installation, in.Enabled)); err != nil {
			return failWith(err)
		}
		return s.getLibraries(ctx)
	}
	return fail(http.StatusNotFound, "Library not found.")
}

// progress returns the running backfill, or the last one from Silo's store.
func (s *Server) progress(ctx context.Context) Progress {
	s.mu.Lock()
	j := s.job
	s.mu.Unlock()
	if j != nil {
		return j.progress()
	}
	p := Progress{State: stateIdle}
	data, found, err := s.host.ReadState(ctx, stateKey)
	if err != nil || !found || json.Unmarshal(data, &p) != nil {
		return Progress{State: stateIdle}
	}
	if p.active() && time.Since(p.Updated) > staleAfter {
		p.State, p.Current = stateInterrupted, ""
	}
	return p
}

func (s *Server) start(ctx context.Context, body []byte) *pluginv1.HandleHTTPResponse {
	var in struct {
		ReplaceLocked bool `json:"replace_locked"`
	}
	if json.Unmarshal(body, &in) != nil {
		return fail(http.StatusBadRequest, "Invalid request.")
	}
	silo, err := s.silo(ctx)
	if err != nil {
		return failWith(err)
	}
	views, err := s.libraries(ctx, silo)
	if err != nil {
		return failWith(err)
	}
	var libs []siloapi.Library
	for _, v := range views {
		if v.Enabled {
			libs = append(libs, v.library)
		}
	}
	if len(libs) == 0 {
		return fail(http.StatusConflict, "Switch on at least one library first.")
	}
	if s.progress(ctx).active() {
		return fail(http.StatusConflict, "A backfill is already running.")
	}

	runCtx, cancel := context.WithCancel(context.Background())
	now := time.Now().UTC()
	j := &job{
		silo: silo, posters: s.posters, replaceLocked: in.ReplaceLocked,
		save: s.save, saveEvery: saveInterval, retryWait: 5 * time.Second, cancel: cancel,
		p: Progress{State: stateCounting, Started: now, Updated: now},
	}
	s.mu.Lock()
	if s.job != nil && s.job.progress().active() {
		s.mu.Unlock()
		cancel()
		return fail(http.StatusConflict, "A backfill is already running.")
	}
	s.job = j
	s.mu.Unlock()
	go func() {
		defer cancel()
		j.run(runCtx, libs)
	}()
	return reply(http.StatusAccepted, j.progress())
}

func (s *Server) stop(ctx context.Context) *pluginv1.HandleHTTPResponse {
	s.mu.Lock()
	if s.job != nil {
		s.job.cancel()
	}
	s.mu.Unlock()
	return reply(http.StatusAccepted, s.progress(ctx))
}

func (s *Server) save(p Progress) {
	data, err := json.Marshal(p)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.host.WriteState(ctx, stateKey, data); err != nil {
		log.Printf("could not store backfill progress: %v", err)
	}
}

func header(req *pluginv1.HandleHTTPRequest, name string) string {
	for k, v := range req.GetHeaders() {
		if strings.EqualFold(k, name) {
			return v
		}
	}
	return ""
}

func file(name, contentType string) *pluginv1.HandleHTTPResponse {
	data, err := webFiles.ReadFile("web/" + name)
	if err != nil {
		return fail(http.StatusNotFound, "Not found.")
	}
	return &pluginv1.HandleHTTPResponse{
		StatusCode: http.StatusOK,
		Headers:    map[string]string{"Content-Type": contentType, "Cache-Control": "no-cache"},
		Body:       data,
	}
}

func reply(status int, v any) *pluginv1.HandleHTTPResponse {
	data, err := json.Marshal(v)
	if err != nil {
		return fail(http.StatusInternalServerError, "Internal error.")
	}
	return &pluginv1.HandleHTTPResponse{
		StatusCode: int32(status),
		Headers:    map[string]string{"Content-Type": "application/json", "Cache-Control": "no-store"},
		Body:       data,
	}
}

func fail(status int, message string) *pluginv1.HandleHTTPResponse {
	return reply(status, map[string]string{"error": message})
}

func failWith(err error) *pluginv1.HandleHTTPResponse {
	if errors.Is(err, errNoKey) {
		return reply(http.StatusConflict, map[string]string{"code": "no_key", "error": "Add a Silo API key in the plugin's settings first."})
	}
	var apiErr *siloapi.Error
	if errors.As(err, &apiErr) && (apiErr.Status == 401 || apiErr.Status == 403) {
		return fail(http.StatusBadGateway, "Silo refused the API key. It needs full access and must belong to an administrator.")
	}
	return fail(http.StatusBadGateway, err.Error())
}
