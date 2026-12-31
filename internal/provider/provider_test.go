package provider

import (
	"context"
	"testing"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/Panda260/silo-plugin-metadata-betterposters/internal/btttr"
)

type fakeChecker struct {
	found bool
	err   error
	asked []string
}

func (f *fakeChecker) Has(_ context.Context, u string) (bool, error) {
	f.asked = append(f.asked, u)
	return f.found, f.err
}

func imagesRequest(t *testing.T, itemType, lang string, ids map[string]any) *pluginv1.GetImagesRequest {
	t.Helper()
	s, err := structpb.NewStruct(ids)
	if err != nil {
		t.Fatal(err)
	}
	return &pluginv1.GetImagesRequest{ItemType: itemType, Language: lang, ProviderIds: s}
}

func TestGetImagesReturnsPoster(t *testing.T) {
	fc := &fakeChecker{found: true}
	s := &Server{checker: fc, opts: btttr.DefaultOptions()}

	resp, err := s.GetImages(context.Background(), imagesRequest(t, "movie", "de", map[string]any{"imdb": "tt0133093", "tmdb": "603"}))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.GetImages()) != 1 {
		t.Fatalf("got %d images, want 1", len(resp.GetImages()))
	}
	img := resp.GetImages()[0]
	want := "https://btttr.cc/poster/imdb/poster-default/tt0133093.jpg?lang=de"
	if img.GetUrl() != want || img.GetKind() != "poster" || img.GetLanguage() != "de" {
		t.Fatalf("image = %v, want poster %s in de", img, want)
	}
	if img.GetMetadata().GetFields()["rating"].GetNumberValue() <= 0 {
		t.Fatalf("poster has no rating")
	}
	if !img.GetMetadata().GetFields()["includes_text"].GetBoolValue() {
		t.Fatalf("poster not marked as having text")
	}
	if len(fc.asked) != 1 || fc.asked[0] != want {
		t.Fatalf("checker asked %v", fc.asked)
	}
}

func TestGetImagesNumericTMDBID(t *testing.T) {
	s := &Server{checker: &fakeChecker{found: true}, opts: btttr.DefaultOptions()}
	resp, err := s.GetImages(context.Background(), imagesRequest(t, "series", "en", map[string]any{"tmdb": float64(1399)}))
	if err != nil {
		t.Fatal(err)
	}
	if got := resp.GetImages()[0].GetUrl(); got != "https://btttr.cc/poster/tmdb/poster-default/series-1399.jpg" {
		t.Fatalf("url = %s", got)
	}
}

func TestGetImagesSkips(t *testing.T) {
	ctx := context.Background()
	s := &Server{checker: &fakeChecker{found: false}, opts: btttr.DefaultOptions()}

	if resp, _ := s.GetImages(ctx, imagesRequest(t, "movie", "en", map[string]any{"imdb": "tt1"})); len(resp.GetImages()) != 0 {
		t.Fatalf("unknown title returned images")
	}

	season := int32(1)
	req := imagesRequest(t, "series", "en", map[string]any{"imdb": "tt1"})
	req.SeasonNumber = &season
	s.checker = &fakeChecker{found: true}
	if resp, _ := s.GetImages(ctx, req); len(resp.GetImages()) != 0 {
		t.Fatalf("season request returned images")
	}

	if resp, _ := s.GetImages(ctx, imagesRequest(t, "episode", "en", map[string]any{"imdb": "tt1"})); len(resp.GetImages()) != 0 {
		t.Fatalf("episode request returned images")
	}
}

func TestGetImagesWithoutVerify(t *testing.T) {
	fc := &fakeChecker{found: false}
	opts := btttr.DefaultOptions()
	opts.Verify = false
	s := &Server{checker: fc, opts: opts}
	resp, err := s.GetImages(context.Background(), imagesRequest(t, "movie", "en", map[string]any{"imdb": "tt1"}))
	if err != nil || len(resp.GetImages()) != 1 {
		t.Fatalf("got %v, %v; want one image", resp, err)
	}
	if len(fc.asked) != 0 {
		t.Fatalf("checker was asked with verify off")
	}
}

func TestGetImagesUnavailable(t *testing.T) {
	s := &Server{checker: &fakeChecker{err: btttr.ErrUnavailable}, opts: btttr.DefaultOptions()}
	_, err := s.GetImages(context.Background(), imagesRequest(t, "movie", "en", map[string]any{"imdb": "tt1"}))
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("err = %v, want Unavailable", err)
	}
}

func TestConfigure(t *testing.T) {
	s := New()
	v, _ := structpb.NewStruct(map[string]any{
		"trend_tags": false, "quality_tags": true, "rating_source": "imdb", "language": "fr", "verify": false,
	})
	if err := s.Configure(context.Background(), []*pluginv1.ConfigEntry{{Key: ConfigKey, Value: v}}); err != nil {
		t.Fatal(err)
	}
	o := s.options()
	if o.TrendTags || !o.QualityTags || o.RatingSource != "imdb" || o.Language != "fr" || o.Verify || !o.Genre {
		t.Fatalf("options = %+v", o)
	}

	if err := s.Configure(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if s.options() != btttr.DefaultOptions() {
		t.Fatalf("empty config did not reset to defaults")
	}
}

func TestMetadataCallsAreEmpty(t *testing.T) {
	s := New()
	ctx := context.Background()
	if r, err := s.GetMetadata(ctx, &pluginv1.GetMetadataRequest{}); err != nil || r.GetItem() != nil {
		t.Fatalf("GetMetadata = %v, %v", r, err)
	}
	if r, err := s.Search(ctx, &pluginv1.SearchMetadataRequest{Query: "x"}); err != nil || len(r.GetResults()) != 0 {
		t.Fatalf("Search = %v, %v", r, err)
	}
}
