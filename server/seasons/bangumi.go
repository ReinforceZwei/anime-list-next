package seasons

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ReinforceZwei/anime-list-next/server/seasons/source"
)

// ErrNoSubject means Bangumi had no exact title match. It is not a transport
// failure: the lineup is kept and the lookup is retried later.
var ErrNoSubject = errors.New("no bangumi subject")

// Subject is the Bangumi data this app stores on a season entry.
type Subject struct {
	ID      int
	Name    string
	NameCN  string
	Summary string
	Date    string
}

// Bangumi looks up public subject data. It is not the lineup source.
type Bangumi struct {
	HTTP  *http.Client
	Sleep source.Sleeper
}

type bgmSearch struct {
	Data []bgmSubject `json:"data"`
}

type bgmSubject struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	NameCN  string `json:"name_cn"`
	Summary string `json:"summary"`
	Date    string `json:"date"`
}

// Find searches anime subjects and returns an exact normalized title match.
func (b *Bangumi) Find(ctx context.Context, titleJP, titleCN string, seasonStart time.Time) (Subject, error) {
	if b == nil {
		return Subject{}, ErrNoSubject
	}
	keyword := strings.TrimSpace(titleJP)
	if keyword == "" {
		keyword = strings.TrimSpace(titleCN)
	}
	if keyword == "" {
		return Subject{}, ErrNoSubject
	}
	q := url.Values{}
	q.Set("limit", "8")
	endpoint := "https://api.bgm.tv/v0/search/subjects?" + q.Encode()
	payload, _ := json.Marshal(map[string]any{
		"keyword": keyword,
		"sort":    "match",
		"filter":  map[string]any{"type": []int{2}},
	})
	resp, err := source.DoRetry(ctx, b.HTTP, func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(payload)))
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", source.UserAgent)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Content-Type", "application/json")
		return req, nil
	}, b.Sleep)
	if err != nil {
		return Subject{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Subject{}, fmt.Errorf("bangumi search http %d", resp.StatusCode)
	}
	var parsed bgmSearch
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&parsed); err != nil {
		return Subject{}, err
	}
	subjects := make([]Subject, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		subjects = append(subjects, Subject{
			ID: item.ID, Name: item.Name, NameCN: item.NameCN, Summary: item.Summary, Date: item.Date,
		})
	}
	picked, ok := PickSubject(titleJP, titleCN, seasonStart, subjects)
	if !ok {
		return Subject{}, ErrNoSubject
	}
	if strings.TrimSpace(picked.Summary) == "" && picked.ID > 0 {
		if full, err := b.subject(ctx, picked.ID); err == nil && full.Summary != "" {
			picked.Summary = full.Summary
			if picked.NameCN == "" {
				picked.NameCN = full.NameCN
			}
		}
	}
	return picked, nil
}

func (b *Bangumi) subject(ctx context.Context, id int) (Subject, error) {
	endpoint := fmt.Sprintf("https://api.bgm.tv/v0/subjects/%d", id)
	resp, err := source.DoRetry(ctx, b.HTTP, func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", source.UserAgent)
		req.Header.Set("Accept", "application/json")
		return req, nil
	}, b.Sleep)
	if err != nil {
		return Subject{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Subject{}, fmt.Errorf("bangumi subject http %d", resp.StatusCode)
	}
	var item bgmSubject
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&item); err != nil {
		return Subject{}, err
	}
	return Subject{ID: item.ID, Name: item.Name, NameCN: item.NameCN, Summary: item.Summary, Date: item.Date}, nil
}

// PickSubject chooses an exact title match. Japanese title wins over Chinese.
// A single exact match is kept even when the air date is missing; several
// exact matches prefer the date closest to the season start.
func PickSubject(titleJP, titleCN string, seasonStart time.Time, subjects []Subject) (Subject, bool) {
	jp := NormalizeTitle(titleJP)
	cn := NormalizeTitle(titleCN)
	var exactJP, exactCN []Subject
	for _, item := range subjects {
		switch {
		case jp != "" && NormalizeTitle(item.Name) == jp:
			exactJP = append(exactJP, item)
		case cn != "" && NormalizeTitle(item.NameCN) == cn:
			exactCN = append(exactCN, item)
		}
	}
	pool := exactJP
	if len(pool) == 0 {
		pool = exactCN
	}
	if len(pool) == 0 {
		return Subject{}, false
	}
	if len(pool) == 1 {
		return pool[0], true
	}
	best := pool[0]
	bestDist := dateDistance(seasonStart, pool[0].Date)
	for _, item := range pool[1:] {
		dist := dateDistance(seasonStart, item.Date)
		if dist < bestDist {
			best = item
			bestDist = dist
		}
	}
	return best, true
}

func dateDistance(seasonStart time.Time, raw string) int64 {
	if len(raw) < 10 || seasonStart.IsZero() {
		return 1 << 62
	}
	t, err := time.Parse("2006-01-02", raw[:10])
	if err != nil {
		return 1 << 62
	}
	d := t.Sub(seasonStart)
	if d < 0 {
		d = -d
	}
	return int64(d)
}
