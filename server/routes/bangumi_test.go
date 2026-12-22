package routes

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestShapeSubject(t *testing.T) {
	raw := upstreamSubject{
		ID:            8,
		Name:          "コードギアス",
		NameCN:        "Code Geass",
		Summary:       "  summary  ",
		Eps:           0,
		TotalEpisodes: 25,
		NSFW:          true,
	}
	raw.Images.Large = "https://lain.bgm.tv/large.jpg"
	raw.Rating.Score = 8.3
	raw.Rating.Rank = 84
	raw.Rating.Total = 100
	for i := 0; i < 10; i++ {
		raw.Tags = append(raw.Tags, struct {
			Name string `json:"name"`
		}{Name: "tag"})
	}

	got := shapeSubject(raw)
	if got.Episodes != 25 || got.Image != raw.Images.Large || !got.NSFW {
		t.Fatalf("shaped: %+v", got)
	}
	if got.Summary != "summary" || len(got.Tags) != bangumiTagLimit {
		t.Fatalf("summary/tags: %+v", got)
	}
}

func TestFetchSubjectStatusAndUserAgent(t *testing.T) {
	const ua = "ReinforceZwei/anime-list-next/test (https://github.com/ReinforceZwei/anime-list-next)"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != ua {
			http.Error(w, "ua", http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case "/v0/subjects/8":
			_, _ = io.WriteString(w, `{"id":8,"name":"R2","name_cn":"鲁路修","eps":25,"images":{"common":"https://lain.bgm.tv/c.jpg"},"rating":{"score":8.3,"rank":84,"total":10},"nsfw":false,"tags":[{"name":"TV"}]}`)
		case "/v0/subjects/9":
			w.WriteHeader(http.StatusNotFound)
		case "/v0/subjects/10":
			w.Header().Set("Retry-After", "12")
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	routes := &BangumiRoutes{userAgent: ua, baseURL: srv.URL, client: srv.Client()}
	got, status, _, err := routes.fetchSubject(context.Background(), 8)
	if err != nil || status != http.StatusOK || got.NameCN != "鲁路修" || got.Image == "" {
		t.Fatalf("ok: status=%d err=%v got=%+v", status, err, got)
	}
	_, status, _, err = routes.fetchSubject(context.Background(), 9)
	if status != http.StatusNotFound || err == nil {
		t.Fatalf("404: status=%d err=%v", status, err)
	}
	_, status, retry, err := routes.fetchSubject(context.Background(), 10)
	if status != http.StatusTooManyRequests || retry != "12" || err == nil {
		t.Fatalf("429: status=%d retry=%s err=%v", status, retry, err)
	}
}
