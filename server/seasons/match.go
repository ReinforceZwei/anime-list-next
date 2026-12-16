package seasons

import (
	"context"
	"strings"
	"time"

	tmdb "github.com/cyruzin/golang-tmdb"

	"github.com/ReinforceZwei/anime-list-next/server/seasons/source"
)

// Hit is one TMDb search result used for scoring.
type Hit struct {
	ID        int
	MediaType string
	Name      string
	Original  string
	Year      string
	Score     float64
}

// SeasonChoice is a TMDb season the matcher can attach to a TV hit.
type SeasonChoice struct {
	Number       int
	AirDate      string
	EpisodeCount int
	Name         string
}

// Candidate is stored on the entry so a person can see what the matcher considered.
type Candidate struct {
	ID            int     `json:"id"`
	MediaType     string  `json:"mediaType"`
	Title         string  `json:"title"`
	OriginalTitle string  `json:"originalTitle"`
	SeasonNumber  int     `json:"seasonNumber,omitempty"`
	Year          string  `json:"year,omitempty"`
	Confidence    float64 `json:"confidence"`
}

// MatchResult is an automatic TMDb decision. Status none leaves the choice to the user.
type MatchResult struct {
	Status       string
	MediaType    string
	ID           int
	SeasonNumber int
	Confidence   float64
	Origin       string
	Candidates   []Candidate
}

// Matcher searches TMDb. A nil matcher skips matching and leaves entries for review.
type Matcher struct {
	Client *tmdb.Client
	Sleep  source.Sleeper
}

// ScoreTitle scores an exact normalized title match. Partial overlap is recorded
// as a weak candidate and is never high enough to auto-match.
func ScoreTitle(titleJP, titleCN, name, original string) float64 {
	jp := NormalizeTitle(titleJP)
	cn := NormalizeTitle(titleCN)
	n := NormalizeTitle(name)
	o := NormalizeTitle(original)
	if jp != "" && (o == jp || n == jp) {
		return 0.96
	}
	if cn != "" && (n == cn || o == cn) {
		return 0.9
	}
	if jp != "" && len(jp) >= 6 && (strings.Contains(o, jp) || strings.Contains(jp, o)) {
		return 0.55
	}
	return 0
}

// ChooseSeason picks the TMDb season whose air date falls in the broadcast
// quarter (with a little slack for late-December premieres). A show with only
// one non-empty season is confident even when the date is missing.
func ChooseSeason(seasonStart time.Time, seasons []SeasonChoice) (int, bool) {
	var regular []SeasonChoice
	for _, season := range seasons {
		if season.Number > 0 && season.EpisodeCount > 0 {
			regular = append(regular, season)
		}
	}
	if len(regular) == 0 {
		return 0, false
	}
	windowStart := seasonStart.AddDate(0, -1, 0)
	windowEnd := seasonStart.AddDate(0, 3, 15)
	var inWindow []SeasonChoice
	for _, season := range regular {
		air, err := time.Parse("2006-01-02", season.AirDate)
		if err != nil || season.AirDate == "" {
			continue
		}
		if !air.Before(windowStart) && !air.After(windowEnd) {
			inWindow = append(inWindow, season)
		}
	}
	if len(inWindow) == 1 {
		return inWindow[0].Number, true
	}
	if len(regular) == 1 {
		return regular[0].Number, true
	}
	return 0, false
}

// Match searches TV first, then movies. Automatic matches require an exact
// title and, for TV, a confident season number.
func (m *Matcher) Match(ctx context.Context, titleJP, titleCN string, seasonStart time.Time) (MatchResult, error) {
	if m == nil || m.Client == nil {
		return MatchResult{Status: MatchNone}, nil
	}
	hits, err := m.searchTV(titleJP)
	if err != nil {
		return MatchResult{}, err
	}
	if titleCN != "" && NormalizeTitle(titleCN) != NormalizeTitle(titleJP) {
		if err := m.pause(ctx); err != nil {
			return MatchResult{}, err
		}
		more, err := m.searchTV(titleCN)
		if err != nil {
			return MatchResult{}, err
		}
		hits = mergeHits(hits, more)
	}
	scoreHits(titleJP, titleCN, hits)
	best, second := topTwo(hits)
	if best.Score >= 0.9 && best.Score-second.Score >= 0.15 {
		if err := m.pause(ctx); err != nil {
			return MatchResult{}, err
		}
		detail, err := m.Client.GetTVDetails(best.ID, map[string]string{"language": "zh-TW"})
		if err == nil && detail != nil {
			choices := make([]SeasonChoice, 0, len(detail.Seasons))
			for _, season := range detail.Seasons {
				choices = append(choices, SeasonChoice{
					Number: season.SeasonNumber, AirDate: season.AirDate,
					EpisodeCount: season.EpisodeCount, Name: season.Name,
				})
			}
			if num, ok := ChooseSeason(seasonStart, choices); ok {
				cands := candidatesFrom(hits, "tv", num)
				return MatchResult{
					Status: MatchAuto, MediaType: "tv", ID: best.ID, SeasonNumber: num,
					Confidence: best.Score, Origin: OriginAuto, Candidates: cands,
				}, nil
			}
		}
	}
	if best.Score < 0.9 {
		if err := m.pause(ctx); err != nil {
			return MatchResult{}, err
		}
		query := titleJP
		if query == "" {
			query = titleCN
		}
		movies, err := m.searchMovies(query)
		if err != nil {
			return MatchResult{}, err
		}
		scoreHits(titleJP, titleCN, movies)
		movieBest, movieSecond := topTwo(movies)
		hits = mergeHits(hits, movies)
		if movieBest.Score >= 0.9 && movieBest.Score-movieSecond.Score >= 0.15 {
			return MatchResult{
				Status: MatchAuto, MediaType: "movie", ID: movieBest.ID,
				Confidence: movieBest.Score, Origin: OriginAuto, Candidates: candidatesFrom(hits, "", 0),
			}, nil
		}
	}
	return MatchResult{Status: MatchNone, Candidates: candidatesFrom(hits, "", 0)}, nil
}

func (m *Matcher) searchTV(query string) ([]Hit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	res, err := m.Client.GetSearchTVShow(query, map[string]string{"language": "zh-TW"})
	if err != nil {
		return nil, err
	}
	if res == nil || res.SearchTVShowsResults == nil {
		return nil, nil
	}
	hits := make([]Hit, 0, len(res.Results))
	for _, item := range res.Results {
		hits = append(hits, Hit{
			ID: int(item.ID), MediaType: "tv", Name: item.Name,
			Original: item.OriginalName, Year: yearOf(item.FirstAirDate),
		})
	}
	return hits, nil
}

func (m *Matcher) searchMovies(query string) ([]Hit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	res, err := m.Client.GetSearchMovies(query, map[string]string{"language": "zh-TW"})
	if err != nil {
		return nil, err
	}
	if res == nil || res.SearchMoviesResults == nil {
		return nil, nil
	}
	hits := make([]Hit, 0, len(res.Results))
	for _, item := range res.Results {
		hits = append(hits, Hit{
			ID: int(item.ID), MediaType: "movie", Name: item.Title,
			Original: item.OriginalTitle, Year: yearOf(item.ReleaseDate),
		})
	}
	return hits, nil
}

func (m *Matcher) pause(ctx context.Context) error {
	sleep := m.Sleep
	if sleep == nil {
		sleep = source.DefaultSleep
	}
	return sleep(ctx, 300*time.Millisecond)
}

func scoreHits(titleJP, titleCN string, hits []Hit) {
	for i := range hits {
		hits[i].Score = ScoreTitle(titleJP, titleCN, hits[i].Name, hits[i].Original)
	}
}

func topTwo(hits []Hit) (Hit, Hit) {
	var best, second Hit
	for _, hit := range hits {
		if hit.Score > best.Score {
			second = best
			best = hit
			continue
		}
		if hit.Score > second.Score {
			second = hit
		}
	}
	return best, second
}

func mergeHits(base, more []Hit) []Hit {
	seen := map[string]bool{}
	for _, hit := range base {
		seen[hit.MediaType+":"+itoa(hit.ID)] = true
	}
	for _, hit := range more {
		key := hit.MediaType + ":" + itoa(hit.ID)
		if seen[key] {
			continue
		}
		seen[key] = true
		base = append(base, hit)
	}
	return base
}

func candidatesFrom(hits []Hit, autoType string, seasonNumber int) []Candidate {
	out := make([]Candidate, 0, 5)
	used := map[string]bool{}
	for _, hit := range hits {
		if hit.Score <= 0 || len(out) >= 5 {
			continue
		}
		key := hit.MediaType + ":" + itoa(hit.ID)
		if used[key] {
			continue
		}
		used[key] = true
		cand := Candidate{
			ID: hit.ID, MediaType: hit.MediaType, Title: hit.Name,
			OriginalTitle: hit.Original, Year: hit.Year, Confidence: hit.Score,
		}
		if hit.MediaType == autoType && hit.ID > 0 {
			cand.SeasonNumber = seasonNumber
		}
		out = append(out, cand)
	}
	return out
}

func yearOf(date string) string {
	if len(date) >= 4 {
		return date[:4]
	}
	return ""
}
