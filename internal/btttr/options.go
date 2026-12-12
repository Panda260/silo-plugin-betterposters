// Package btttr builds poster URLs for btttr.cc and checks whether a title has
// a styled poster there.
package btttr

import (
	"strings"
)

// Options mirrors the plugin settings that shape a poster.
type Options struct {
	TrendTags    bool   // trending / new / chart badges
	QualityTags  bool   // 4K, Dolby Vision, Atmos, ...
	Genre        bool   // genre line
	Rating       bool   // rating badge
	RatingSource string // "average" or one of the keys in ratingSources
	AgeRating    bool   // PG-13, TV-MA, FSK, ...
	// Language is "auto" (follow the library's metadata language), "en", or
	// one of the codes in languages.
	Language string
	// TMDBFallback uses the TMDB ID when a title has no IMDb ID.
	TMDBFallback bool
	// Verify asks btttr.cc before offering a poster and skips titles it has no
	// styled poster for.
	Verify bool
}

// DefaultOptions are the settings a fresh install starts with.
func DefaultOptions() Options {
	return Options{
		TrendTags:    true,
		QualityTags:  false,
		Genre:        true,
		Rating:       true,
		RatingSource: "average",
		AgeRating:    false,
		Language:     "auto",
		TMDBFallback: true,
		Verify:       true,
	}
}

// ratingSources maps the setting value to btttr.cc's rs= code. "average" sends
// no code.
var ratingSources = map[string]string{
	"imdb":            "IM",
	"tmdb":            "TM",
	"rotten_tomatoes": "RT",
	"metacritic":      "MC",
	"trakt":           "TR",
	"letterboxd":      "LB",
	"roger_ebert":     "RE",
}

// languages are the poster languages btttr.cc renders besides English, keyed
// by the lang= code it expects.
var languages = map[string]bool{
	"es": true, "fr": true, "de": true, "pt-BR": true, "pt-PT": true,
	"it": true, "nl": true, "pl": true, "ru": true, "tr": true, "ar": true,
	"ja": true, "ko": true, "zh": true, "hi": true, "sv": true, "cs": true,
}

// LanguageCode returns the lang= code for a poster, or "" for English. With
// Language "auto" it follows libraryLang (a BCP 47 tag such as "de" or
// "pt-BR"); a language btttr.cc does not render falls back to English.
func (o Options) LanguageCode(libraryLang string) string {
	lang := strings.TrimSpace(o.Language)
	if lang == "" || strings.EqualFold(lang, "auto") {
		lang = libraryLang
	}
	return normalizeLanguage(lang)
}

func normalizeLanguage(tag string) string {
	tag = strings.ReplaceAll(strings.TrimSpace(tag), "_", "-")
	if tag == "" {
		return ""
	}
	parts := strings.SplitN(tag, "-", 2)
	primary := strings.ToLower(parts[0])
	if primary == "pt" {
		if len(parts) == 2 && strings.EqualFold(parts[1], "PT") {
			return "pt-PT"
		}
		return "pt-BR"
	}
	if languages[primary] {
		return primary
	}
	return ""
}

// RatingSourceCode returns the rs= code, or "" for the average rating.
func (o Options) RatingSourceCode() string {
	return ratingSources[strings.ToLower(strings.TrimSpace(o.RatingSource))]
}
