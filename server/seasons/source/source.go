// Package source defines the normalized season lineup and the adapter
// boundary. Adapters are the only code that knows a particular site's markup
// or URL layout; everything after Parse is source-agnostic.
package source

import (
	"context"
	"net/http"
	"time"
)

const (
	GroupMain   = "main"
	GroupFooter = "footer"

	// UserAgent identifies this app to yuc.wiki, Bangumi, and cover CDNs.
	UserAgent = "anime-list-next/season-sync (+https://github.com/ReinforceZwei/anime-list-next)"
)

// Link is an outbound URL from a lineup entry (official site, PV, ...).
type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Entry is one normalized title. Identity is not decided here.
type Entry struct {
	Marker         string `json:"marker"`
	Order          int    `json:"order"`
	Group          string `json:"group"`
	Category       string `json:"category"`
	Tags           string `json:"tags"`
	FooterKind     string `json:"footerKind,omitempty"`
	TitleCN        string `json:"titleCn"`
	TitleJP        string `json:"titleJp"`
	Broadcast      string `json:"broadcast,omitempty"`
	BroadcastExtra string `json:"broadcastExtra,omitempty"`
	Staff          string `json:"staff,omitempty"`
	Cast           string `json:"cast,omitempty"`
	CoverURL       string `json:"coverUrl"`
	Links          []Link `json:"links,omitempty"`
}

// Snapshot is a parsed season page. SeasonKey is taken from the page itself
// so the core can reject a body that is not the season it requested.
type Snapshot struct {
	SeasonKey      string         `json:"seasonKey"`
	Label          string         `json:"label"`
	SeasonName     string         `json:"seasonName"`
	SourceURL      string         `json:"sourceUrl"`
	DeclaredCount  int            `json:"declaredCount"`
	CategoryCounts map[string]int `json:"categoryCounts"`
	Entries        []Entry        `json:"entries"`
}

// Page is the raw fetch result for one season URL.
type Page struct {
	NotModified  bool
	NotPublished bool
	ETag         string
	LastModified string
	Body         []byte
	StatusCode   int
}

// Adapter fetches and parses one lineup source.
type Adapter interface {
	ID() string
	SeasonURL(seasonKey string) string
	Fetch(ctx context.Context, seasonKey, etag, lastModified string) (Page, error)
	Parse(body []byte) (Snapshot, error)
	// CoverHeaders returns extra headers for downloading a poster URL, such as
	// a Referer required by the CDN. Nil means no extra headers.
	CoverHeaders(coverURL string) http.Header
}

// Sleeper waits between attempts. Tests pass a function that returns immediately.
type Sleeper func(ctx context.Context, d time.Duration) error

// DefaultSleep waits using a timer and respects cancellation.
func DefaultSleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
