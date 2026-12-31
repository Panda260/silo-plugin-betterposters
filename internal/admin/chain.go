package admin

import (
	"slices"

	"github.com/Panda260/silo-plugin-metadata-betterposters/internal/siloapi"
)

// posterLevels are the content levels btttr.cc has posters for.
var posterLevels = []string{"movie", "series"}

func isOurs(e siloapi.ChainEntry) bool { return e.CapabilityID == CapabilityID }

// effectiveChain is the library's own chain, completed with the default
// movie and series levels when it has neither.
func effectiveChain(own, defaults []siloapi.ChainLevel) []siloapi.ChainLevel {
	out := slices.Clone(own)
	if slices.ContainsFunc(own, isPosterLevel) {
		return out
	}
	for _, l := range defaults {
		if len(own) == 0 || isPosterLevel(l) {
			out = append(out, l)
		}
	}
	return out
}

func isPosterLevel(l siloapi.ChainLevel) bool { return slices.Contains(posterLevels, l.Level) }

// chainState reports whether a chain has movies or series, whether
// BetterPosters is on in it, and whether it is the first remote provider
// everywhere it is on.
func chainState(levels []siloapi.ChainLevel) (relevant, enabled, first bool) {
	first = true
	for _, l := range levels {
		if !isPosterLevel(l) {
			continue
		}
		relevant = true
		entries := sorted(l.Entries)
		if !slices.ContainsFunc(entries, func(e siloapi.ChainEntry) bool { return isOurs(e) && e.Enabled }) {
			continue
		}
		enabled = true
		for _, e := range entries {
			if e.Local || !e.Enabled {
				continue
			}
			first = first && isOurs(e)
			break
		}
	}
	return relevant, enabled, enabled && first
}

// withPlugin returns the chain with BetterPosters switched on or off for
// movies and series. On puts it before every other remote provider, because
// Silo takes the poster of the first one. Other providers keep their order
// and state.
func withPlugin(levels []siloapi.ChainLevel, installationID string, on bool) []siloapi.ChainLevel {
	out := make([]siloapi.ChainLevel, 0, len(levels))
	for _, l := range levels {
		entries := sorted(l.Entries)
		if isPosterLevel(l) {
			i := slices.IndexFunc(entries, isOurs)
			switch {
			case !on && i >= 0:
				entries[i].Enabled = false
			case on:
				ours := siloapi.ChainEntry{InstallationID: installationID, CapabilityID: CapabilityID}
				if i >= 0 {
					ours = entries[i]
					entries = slices.Delete(entries, i, i+1)
				}
				ours.Enabled = true
				at := 0
				for at < len(entries) && entries[at].Local {
					at++
				}
				entries = slices.Insert(entries, at, ours)
			}
			for i := range entries {
				entries[i].Priority = i
			}
		}
		out = append(out, siloapi.ChainLevel{Level: l.Level, Entries: entries})
	}
	return out
}

func sorted(entries []siloapi.ChainEntry) []siloapi.ChainEntry {
	out := slices.Clone(entries)
	slices.SortStableFunc(out, func(a, b siloapi.ChainEntry) int {
		if a.Local != b.Local {
			if a.Local {
				return -1
			}
			return 1
		}
		return a.Priority - b.Priority
	})
	return out
}
