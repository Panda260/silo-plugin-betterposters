package btttr

import (
	"net/url"
	"regexp"
	"strings"
)

// BaseURL is the btttr.cc origin. Tests replace it.
var BaseURL = "https://btttr.cc"

var (
	imdbPattern = regexp.MustCompile(`^tt\d+$`)
	tmdbPattern = regexp.MustCompile(`^\d+$`)
)

// PosterID picks the identifier btttr.cc looks a title up by: the IMDb ID, or
// with TMDB fallback on, "movie-<tmdb>" / "series-<tmdb>". ok is false when the
// title has neither or the item type is not a movie or series.
func PosterID(itemType string, ids map[string]string, tmdbFallback bool) (source, id string, ok bool) {
	kind := itemKind(itemType)
	if kind == "" {
		return "", "", false
	}
	if imdb := strings.TrimSpace(ids["imdb"]); imdbPattern.MatchString(imdb) {
		return "imdb", imdb, true
	}
	if tmdbFallback {
		if tmdb := strings.TrimSpace(ids["tmdb"]); tmdbPattern.MatchString(tmdb) {
			return "tmdb", kind + "-" + tmdb, true
		}
	}
	return "", "", false
}

func itemKind(itemType string) string {
	switch strings.ToLower(strings.TrimSpace(itemType)) {
	case "movie", "movies":
		return "movie"
	case "series", "show", "shows", "tv", "tvshow":
		return "series"
	}
	return ""
}

// PosterURL builds the btttr.cc poster URL for a title. The URL scheme and the
// order of its parts follow neurekadev/better-posters (GPL-3.0),
// https://github.com/neurekadev/better-posters.
//
// The path segment encodes the overlay set: "poster" carries genre and rating,
// "poster-r" rating only, "poster-g" genre only, "poster-n" neither; "q" adds
// quality badges and "a" the age rating, e.g. "poster-qa" or "poster-rq".
func PosterURL(source, id string, o Options, libraryLang string) string {
	var b strings.Builder
	b.WriteString(strings.TrimRight(BaseURL, "/"))
	b.WriteString("/")
	b.WriteString(posterPath(o))
	b.WriteString("/")
	b.WriteString(source)
	b.WriteString("/poster-default/")
	b.WriteString(url.PathEscape(id))
	b.WriteString(".jpg")

	// btttr.cc reads the parameters in this order; keep it stable so the
	// same settings always produce the same URL (Silo caches by URL).
	var query []string
	if !o.TrendTags {
		query = append(query, "tag=none")
	}
	if lang := o.LanguageCode(libraryLang); lang != "" {
		query = append(query, "lang="+url.QueryEscape(lang))
	}
	if rs := o.RatingSourceCode(); o.Rating && rs != "" {
		query = append(query, "rs="+rs)
	}
	if len(query) > 0 {
		b.WriteString("?")
		b.WriteString(strings.Join(query, "&"))
	}
	return b.String()
}

func posterPath(o Options) string {
	var suffix string
	switch {
	case o.Genre && o.Rating:
		suffix = ""
	case o.Rating:
		suffix = "r"
	case o.Genre:
		suffix = "g"
	default:
		suffix = "n"
	}
	if o.QualityTags {
		suffix += "q"
	}
	if o.AgeRating {
		suffix += "a"
	}
	if suffix == "" {
		return "poster"
	}
	return "poster-" + suffix
}
