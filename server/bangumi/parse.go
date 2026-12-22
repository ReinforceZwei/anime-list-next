package bangumi

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Entry is one Bangumi subject mapped onto a TMDb title.
// SeasonExplicit is false when the dataset id was "tv/<id>" with no season
// segment; TmdbSeasonNumber is then a placeholder (1) until verified against
// TMDb's season list.
type Entry struct {
	TmdbID           int    `json:"tmdbId"`
	TmdbSeasonNumber int    `json:"tmdbSeasonNumber,omitempty"`
	TmdbMediaType    string `json:"tmdbMediaType"`
	SeasonExplicit   bool   `json:"seasonExplicit"`
	Title            string `json:"title,omitempty"`
	Begin            string `json:"begin,omitempty"`
}

// SeasonAir is the slice of a TMDb season list needed to pick a season.
type SeasonAir struct {
	Number  int
	AirDate string
}

var tmdbIDPattern = regexp.MustCompile(`^(tv|movie)/(\d+)(?:/season/(\d+))?(?:/episode/\d+)?$`)

// ParseTmdbSiteID reads a bangumi-data TMDb site id.
//
//	tv/<id>/season/<n>[/episode/<e>] → tv, explicit season n
//	tv/<id>                           → tv, season 1, not explicit
//	movie/<id>                        → movie
//
// The id prefix decides the media type. Anything else (slugs, unknown shapes)
// is rejected.
func ParseTmdbSiteID(id string) (entry Entry, ok bool) {
	m := tmdbIDPattern.FindStringSubmatch(strings.TrimSpace(id))
	if m == nil {
		return Entry{}, false
	}
	tmdbID, err := strconv.Atoi(m[2])
	if err != nil || tmdbID <= 0 {
		return Entry{}, false
	}
	entry.TmdbID = tmdbID
	entry.TmdbMediaType = m[1]
	if m[1] == "movie" {
		entry.SeasonExplicit = true
		return entry, true
	}
	if m[3] == "" {
		entry.TmdbSeasonNumber = 1
		entry.SeasonExplicit = false
		return entry, true
	}
	season, err := strconv.Atoi(m[3])
	if err != nil || season < 0 {
		return Entry{}, false
	}
	entry.TmdbSeasonNumber = season
	entry.SeasonExplicit = true
	return entry, true
}

// NormalizeBegin converts a bangumi-data begin value to a calendar date in
// Asia/Tokyo. Midnight-JST instants are stored as the previous day at 15:00Z,
// so the UTC date is one day early.
func NormalizeBegin(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if len(raw) == 10 && raw[4] == '-' && raw[7] == '-' {
		if _, err := time.Parse("2006-01-02", raw); err == nil {
			return raw
		}
	}
	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		if len(raw) >= 10 {
			if _, err := time.Parse("2006-01-02", raw[:10]); err == nil {
				return raw[:10]
			}
		}
		return ""
	}
	loc, locErr := time.LoadLocation("Asia/Tokyo")
	if locErr != nil {
		loc = time.FixedZone("JST", 9*60*60)
	}
	return t.In(loc).Format("2006-01-02")
}

// ResolveInferredSeason picks a regular season (season_number > 0) for a
// dataset id that did not name one.
//
// A single regular season is that season. Several seasons are matched by the
// closest air date to begin, and only when that date is within 180 days —
// otherwise the result is season 1 and confident is false, so callers do not
// cache the guess as verified.
func ResolveInferredSeason(begin string, seasons []SeasonAir) (number int, confident bool) {
	type cand struct {
		number  int
		date    time.Time
		hasDate bool
	}
	regular := make([]cand, 0, len(seasons))
	for _, s := range seasons {
		if s.Number <= 0 {
			continue
		}
		c := cand{number: s.Number}
		if d, ok := parseDay(NormalizeBegin(s.AirDate)); ok {
			c.date = d
			c.hasDate = true
		}
		regular = append(regular, c)
	}
	if len(regular) == 0 {
		return 1, true
	}
	if len(regular) == 1 {
		return regular[0].number, true
	}
	beginDay, ok := parseDay(NormalizeBegin(begin))
	if !ok {
		return 1, false
	}
	best := -1
	var bestDist time.Duration
	for i, c := range regular {
		if !c.hasDate {
			continue
		}
		dist := beginDay.Sub(c.date)
		if dist < 0 {
			dist = -dist
		}
		if best == -1 || dist < bestDist || (dist == bestDist && c.number < regular[best].number) {
			best = i
			bestDist = dist
		}
	}
	if best == -1 {
		return 1, false
	}
	if bestDist > 180*24*time.Hour {
		return 1, false
	}
	return regular[best].number, true
}

func parseDay(value string) (time.Time, bool) {
	if value == "" {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

type datasetItem struct {
	Title string    `json:"title"`
	Begin string    `json:"begin"`
	Sites []siteRef `json:"sites"`
}

type siteRef struct {
	Site string     `json:"site"`
	ID   flexString `json:"id"`
}

type flexString string

func (f *flexString) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*f = flexString(s)
		return nil
	}
	*f = flexString(b)
	return nil
}

// ParseDataset reads a bangumi-data dist/data.json document (either the
// object form with an items array, or a bare array) and keeps items that have
// both a Bangumi subject id and a parseable TMDb id.
// The first occurrence of a Bangumi id wins.
func ParseDataset(data []byte) (map[int]Entry, error) {
	items, err := decodeItems(data)
	if err != nil {
		return nil, err
	}
	out := make(map[int]Entry, len(items))
	for _, item := range items {
		var parsed *Entry
		var bgmIDs []int
		for _, site := range item.Sites {
			switch site.Site {
			case "tmdb":
				if parsed != nil {
					continue
				}
				entry, ok := ParseTmdbSiteID(string(site.ID))
				if !ok {
					continue
				}
				entry.Title = strings.TrimSpace(item.Title)
				entry.Begin = NormalizeBegin(item.Begin)
				parsed = &entry
			case "bangumi":
				id, err := strconv.Atoi(strings.TrimSpace(string(site.ID)))
				if err != nil || id <= 0 {
					continue
				}
				bgmIDs = append(bgmIDs, id)
			}
		}
		if parsed == nil {
			continue
		}
		for _, id := range bgmIDs {
			if _, exists := out[id]; exists {
				continue
			}
			out[id] = *parsed
		}
	}
	return out, nil
}

func decodeItems(data []byte) ([]datasetItem, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil
	}
	if trimmed[0] == '[' {
		var items []datasetItem
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, err
		}
		return items, nil
	}
	var doc struct {
		Items []datasetItem `json:"items"`
	}
	if err := json.Unmarshal(trimmed, &doc); err != nil {
		return nil, err
	}
	return doc.Items, nil
}
