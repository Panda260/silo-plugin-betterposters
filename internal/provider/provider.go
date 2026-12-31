// Package provider implements the metadata_provider.v1 capability. It is an
// artwork-only provider: it never identifies titles and returns no metadata,
// only a styled btttr.cc poster for movies and series, looked up by the IMDb or
// TMDB ID another provider already matched.
package provider

import (
	"context"
	"errors"
	"log"
	"strconv"
	"strings"
	"sync"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/Panda260/silo-plugin-metadata-betterposters/internal/btttr"
)

// Poster size btttr.cc renders.
const (
	posterWidth  = 500
	posterHeight = 750
)

// posterRating is reported with every poster. Silo replaces an item's current
// poster on a normal refresh only with an image that carries a rating, so a
// positive value lets new settings reach already-matched titles.
const posterRating = 10.0

// checker is the subset of btttr.Checker the server uses.
type checker interface {
	Has(ctx context.Context, posterURL string) (bool, error)
}

// Server answers the host's metadata_provider.v1 calls.
type Server struct {
	pluginv1.UnimplementedMetadataProviderServer

	checker checker

	mu   sync.RWMutex
	opts btttr.Options

	unavailableLogged sync.Once
}

// New returns a Server with default settings.
func New() *Server {
	return &Server{checker: btttr.NewChecker(), opts: btttr.DefaultOptions()}
}

// Configure applies the plugin's saved settings.
func (s *Server) Configure(_ context.Context, entries []*pluginv1.ConfigEntry) error {
	opts := btttr.DefaultOptions()
	for _, e := range entries {
		if e.GetKey() == ConfigKey && e.GetValue() != nil {
			opts = optionsFromMap(e.GetValue().AsMap())
		}
	}
	s.mu.Lock()
	s.opts = opts
	s.mu.Unlock()
	return nil
}

func (s *Server) options() btttr.Options {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.opts
}

// Search never matches: this provider does not identify titles.
func (s *Server) Search(context.Context, *pluginv1.SearchMetadataRequest) (*pluginv1.SearchMetadataResponse, error) {
	return &pluginv1.SearchMetadataResponse{}, nil
}

// GetMetadata returns no item. Silo calls it for every lookup provider; an
// empty answer tells it there is no metadata to merge.
func (s *Server) GetMetadata(context.Context, *pluginv1.GetMetadataRequest) (*pluginv1.GetMetadataResponse, error) {
	return &pluginv1.GetMetadataResponse{}, nil
}

// GetPersonDetail returns no person.
func (s *Server) GetPersonDetail(context.Context, *pluginv1.GetPersonDetailRequest) (*pluginv1.GetPersonDetailResponse, error) {
	return &pluginv1.GetPersonDetailResponse{}, nil
}

// GetSeasons returns no seasons.
func (s *Server) GetSeasons(context.Context, *pluginv1.GetSeasonsRequest) (*pluginv1.GetSeasonsResponse, error) {
	return &pluginv1.GetSeasonsResponse{}, nil
}

// GetEpisodes returns no episodes.
func (s *Server) GetEpisodes(context.Context, *pluginv1.GetEpisodesRequest) (*pluginv1.GetEpisodesResponse, error) {
	return &pluginv1.GetEpisodesResponse{}, nil
}

// Poster returns the btttr.cc poster URL for a movie or series under the
// current settings, or "" when there is none.
func (s *Server) Poster(ctx context.Context, itemType string, ids map[string]string, libraryLang string) (string, error) {
	opts := s.options()
	source, id, ok := btttr.PosterID(itemType, ids, opts.TMDBFallback)
	if !ok {
		return "", nil
	}
	posterURL := btttr.PosterURL(source, id, opts, libraryLang)
	if opts.Verify {
		if found, err := s.checker.Has(ctx, posterURL); err != nil || !found {
			return "", err
		}
	}
	return posterURL, nil
}

// GetImages returns the btttr.cc poster for a movie or series.
func (s *Server) GetImages(ctx context.Context, req *pluginv1.GetImagesRequest) (*pluginv1.GetImagesResponse, error) {
	// btttr.cc has no season posters.
	if req.SeasonNumber != nil {
		return &pluginv1.GetImagesResponse{}, nil
	}

	posterURL, err := s.Poster(ctx, req.GetItemType(), stringMap(req.GetProviderIds()), req.GetLanguage())
	if errors.Is(err, btttr.ErrUnavailable) {
		s.unavailableLogged.Do(func() {
			log.Printf("btttr.cc is not answering; posters are skipped until it does: %v", err)
		})
		return nil, status.Error(codes.Unavailable, "btttr.cc unavailable")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if posterURL == "" {
		return &pluginv1.GetImagesResponse{}, nil
	}

	md, _ := structpb.NewStruct(map[string]any{
		"rating":        posterRating,
		"includes_text": true,
	})
	return &pluginv1.GetImagesResponse{Images: []*pluginv1.ImageRecord{{
		Kind:     "poster",
		Url:      posterURL,
		Language: imageLanguage(req.GetLanguage(), s.options()),
		Width:    posterWidth,
		Height:   posterHeight,
		Metadata: md,
	}}}, nil
}

// imageLanguage is the language the poster is reported in. Silo ranks posters
// by language first and provider order second, so the poster is reported in
// the library's language: that way, with this provider first in the chain,
// its poster wins over the other providers' posters in that language.
func imageLanguage(libraryLang string, opts btttr.Options) string {
	if lang := strings.TrimSpace(libraryLang); lang != "" {
		return lang
	}
	if code := opts.LanguageCode(""); code != "" {
		return code
	}
	return "en"
}

func stringMap(s *structpb.Struct) map[string]string {
	out := map[string]string{}
	for k, v := range s.GetFields() {
		switch x := v.GetKind().(type) {
		case *structpb.Value_StringValue:
			out[k] = x.StringValue
		case *structpb.Value_NumberValue:
			out[k] = strconv.FormatFloat(x.NumberValue, 'f', -1, 64)
		}
	}
	return out
}
