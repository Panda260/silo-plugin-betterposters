package btttr

import "testing"

func TestPosterID(t *testing.T) {
	cases := []struct {
		name       string
		itemType   string
		ids        map[string]string
		fallback   bool
		wantSource string
		wantID     string
		wantOK     bool
	}{
		{"imdb wins", "movie", map[string]string{"imdb": "tt0133093", "tmdb": "603"}, true, "imdb", "tt0133093", true},
		{"tmdb movie", "movie", map[string]string{"tmdb": "603"}, true, "tmdb", "movie-603", true},
		{"tmdb series", "series", map[string]string{"tmdb": "1399"}, true, "tmdb", "series-1399", true},
		{"tmdb without fallback", "movie", map[string]string{"tmdb": "603"}, false, "", "", false},
		{"bad imdb", "movie", map[string]string{"imdb": "nm123"}, false, "", "", false},
		{"episode", "episode", map[string]string{"imdb": "tt0133093"}, true, "", "", false},
		{"no ids", "movie", map[string]string{}, true, "", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src, id, ok := PosterID(c.itemType, c.ids, c.fallback)
			if src != c.wantSource || id != c.wantID || ok != c.wantOK {
				t.Fatalf("PosterID = (%q, %q, %v), want (%q, %q, %v)", src, id, ok, c.wantSource, c.wantID, c.wantOK)
			}
		})
	}
}

func TestPosterURL(t *testing.T) {
	d := DefaultOptions()
	cases := []struct {
		name    string
		mutate  func(*Options)
		libLang string
		want    string
	}{
		{"defaults english", nil, "en", "https://btttr.cc/poster/imdb/poster-default/tt1.jpg"},
		{"auto german", nil, "de", "https://btttr.cc/poster/imdb/poster-default/tt1.jpg?lang=de"},
		{"auto region tag", nil, "de-DE", "https://btttr.cc/poster/imdb/poster-default/tt1.jpg?lang=de"},
		{"auto portuguese", nil, "pt", "https://btttr.cc/poster/imdb/poster-default/tt1.jpg?lang=pt-BR"},
		{"auto unsupported", nil, "da", "https://btttr.cc/poster/imdb/poster-default/tt1.jpg"},
		{"fixed language", func(o *Options) { o.Language = "fr" }, "de", "https://btttr.cc/poster/imdb/poster-default/tt1.jpg?lang=fr"},
		{"fixed english", func(o *Options) { o.Language = "en" }, "de", "https://btttr.cc/poster/imdb/poster-default/tt1.jpg"},
		{"no trend tags", func(o *Options) { o.TrendTags = false }, "", "https://btttr.cc/poster/imdb/poster-default/tt1.jpg?tag=none"},
		{"rating only", func(o *Options) { o.Genre = false }, "", "https://btttr.cc/poster-r/imdb/poster-default/tt1.jpg"},
		{"genre only", func(o *Options) { o.Rating = false; o.RatingSource = "imdb" }, "", "https://btttr.cc/poster-g/imdb/poster-default/tt1.jpg"},
		{"neither", func(o *Options) { o.Rating = false; o.Genre = false }, "", "https://btttr.cc/poster-n/imdb/poster-default/tt1.jpg"},
		{"quality and age", func(o *Options) { o.QualityTags = true; o.AgeRating = true }, "", "https://btttr.cc/poster-qa/imdb/poster-default/tt1.jpg"},
		{"rating only quality", func(o *Options) { o.Genre = false; o.QualityTags = true }, "", "https://btttr.cc/poster-rq/imdb/poster-default/tt1.jpg"},
		{"all params", func(o *Options) { o.TrendTags = false; o.RatingSource = "rotten_tomatoes" }, "ja", "https://btttr.cc/poster/imdb/poster-default/tt1.jpg?tag=none&lang=ja&rs=RT"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			o := d
			if c.mutate != nil {
				c.mutate(&o)
			}
			if got := PosterURL("imdb", "tt1", o, c.libLang); got != c.want {
				t.Fatalf("PosterURL = %q, want %q", got, c.want)
			}
		})
	}
}
