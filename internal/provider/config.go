package provider

import (
	"strings"

	"github.com/Panda260/silo-plugin-metadata-betterposters/internal/btttr"
)

// ConfigKey is the global config section the manifest declares.
const ConfigKey = "posters"

// optionsFromMap applies saved settings over the defaults. Missing or
// wrongly typed values keep their default, so a fresh install works with no
// settings saved.
func optionsFromMap(m map[string]any) btttr.Options {
	o := btttr.DefaultOptions()
	boolField(m, "trend_tags", &o.TrendTags)
	boolField(m, "quality_tags", &o.QualityTags)
	boolField(m, "genre", &o.Genre)
	boolField(m, "rating", &o.Rating)
	boolField(m, "age_rating", &o.AgeRating)
	boolField(m, "tmdb_fallback", &o.TMDBFallback)
	boolField(m, "verify", &o.Verify)
	stringField(m, "rating_source", &o.RatingSource)
	stringField(m, "language", &o.Language)
	return o
}

func boolField(m map[string]any, key string, dst *bool) {
	if v, ok := m[key].(bool); ok {
		*dst = v
	}
}

func stringField(m map[string]any, key string, dst *string) {
	if v, ok := m[key].(string); ok && strings.TrimSpace(v) != "" {
		*dst = strings.TrimSpace(v)
	}
}
