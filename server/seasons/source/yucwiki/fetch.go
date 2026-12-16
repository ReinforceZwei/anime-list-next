package yucwiki

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/ReinforceZwei/anime-list-next/server/seasons/source"
)

// Adapter fetches https://yuc.wiki/YYYYMM/ and parses it.
type Adapter struct {
	Client *http.Client
	Sleep  source.Sleeper
}

func (a *Adapter) ID() string { return "yucwiki" }

func (a *Adapter) SeasonURL(seasonKey string) string {
	return "https://yuc.wiki/" + seasonKey + "/"
}

func (a *Adapter) Parse(body []byte) (source.Snapshot, error) {
	return Parse(body)
}

// CoverHeaders asks bilibili's CDN for the poster. Those images were observed
// to reject downloads that do not send a bilibili Referer.
func (a *Adapter) CoverHeaders(coverURL string) http.Header {
	h := make(http.Header)
	if strings.Contains(coverURL, "hdslb.com") || strings.Contains(coverURL, "bilibili.com") {
		h.Set("Referer", "https://www.bilibili.com/")
	}
	return h
}

// Fetch loads one season page. A 404 is "not published yet", not an error.
// A 304 leaves Body empty and sets NotModified. Transport failures, 429, and
// 5xx are retried by source.DoRetry; parse errors are not retried here.
func (a *Adapter) Fetch(ctx context.Context, seasonKey, etag, lastModified string) (source.Page, error) {
	pageURL := a.SeasonURL(seasonKey)
	resp, err := source.DoRetry(ctx, a.Client, func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", source.UserAgent)
		req.Header.Set("Accept", "text/html,application/xhtml+xml")
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
		if lastModified != "" {
			req.Header.Set("If-Modified-Since", lastModified)
		}
		return req, nil
	}, a.Sleep)
	if err != nil {
		return source.Page{}, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNotModified:
		return source.Page{
			NotModified:  true,
			ETag:         etag,
			LastModified: lastModified,
			StatusCode:   resp.StatusCode,
		}, nil
	case http.StatusNotFound:
		return source.Page{NotPublished: true, StatusCode: resp.StatusCode}, nil
	case http.StatusOK:
		body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		if err != nil {
			return source.Page{}, err
		}
		return source.Page{
			ETag:         resp.Header.Get("ETag"),
			LastModified: resp.Header.Get("Last-Modified"),
			Body:         body,
			StatusCode:   resp.StatusCode,
		}, nil
	default:
		return source.Page{}, fmt.Errorf("yuc.wiki %s returned http %d", seasonKey, resp.StatusCode)
	}
}
