package bangumi

import (
	"testing"
)

func TestParseTmdbSiteID(t *testing.T) {
	cases := []struct {
		in       string
		ok       bool
		media    string
		id       int
		season   int
		explicit bool
	}{
		{"tv/134667/season/2", true, "tv", 134667, 2, true},
		{"tv/10826", true, "tv", 10826, 1, false},
		{"movie/324443", true, "movie", 324443, 0, true},
		{"tv/57706/season/1/episode/19", true, "tv", 57706, 1, true},
		{"tv/31709/season/0/episode/11", true, "tv", 31709, 0, true},
		{"tv/308934-mofusand", false, "", 0, 0, false},
		{"", false, "", 0, 0, false},
	}
	for _, tc := range cases {
		got, ok := ParseTmdbSiteID(tc.in)
		if ok != tc.ok {
			t.Fatalf("%s ok=%v want %v", tc.in, ok, tc.ok)
		}
		if !ok {
			continue
		}
		if got.TmdbMediaType != tc.media || got.TmdbID != tc.id || got.TmdbSeasonNumber != tc.season || got.SeasonExplicit != tc.explicit {
			t.Fatalf("%s → %+v", tc.in, got)
		}
	}
}

func TestNormalizeBegin(t *testing.T) {
	if got := NormalizeBegin("2024-10-01"); got != "2024-10-01" {
		t.Fatalf("date: %s", got)
	}
	// 15:00Z is midnight JST of the next calendar day.
	if got := NormalizeBegin("2024-09-30T15:00:00.000Z"); got != "2024-10-01" {
		t.Fatalf("jst midnight: %s", got)
	}
	if got := NormalizeBegin(""); got != "" {
		t.Fatalf("empty: %q", got)
	}
}

func TestResolveInferredSeason(t *testing.T) {
	seasons := []SeasonAir{
		{Number: 0, AirDate: "2019-12-01"},
		{Number: 1, AirDate: "2020-01-01"},
		{Number: 2, AirDate: "2021-01-01"},
	}
	if n, ok := ResolveInferredSeason("2021-01-10", seasons); n != 2 || !ok {
		t.Fatalf("closest later season: %d %v", n, ok)
	}
	if n, ok := ResolveInferredSeason("2020-06-01", seasons); n != 1 || !ok {
		t.Fatalf("midpoint closer to first: %d %v", n, ok)
	}
	near := []SeasonAir{
		{Number: 1, AirDate: "2024-01-06"},
		{Number: 2, AirDate: "2024-10-05"},
	}
	if n, ok := ResolveInferredSeason("2024-10-03", near); n != 2 || !ok {
		t.Fatalf("two days before season 2: %d %v", n, ok)
	}
	if n, ok := ResolveInferredSeason("", seasons); n != 1 || ok {
		t.Fatalf("missing begin: %d %v", n, ok)
	}
	if n, ok := ResolveInferredSeason("1990-01-01", seasons); n != 1 || ok {
		t.Fatalf("too far: %d %v", n, ok)
	}
	only := []SeasonAir{{Number: 3, AirDate: "2022-04-01"}, {Number: 0, AirDate: "2022-01-01"}}
	if n, ok := ResolveInferredSeason("", only); n != 3 || !ok {
		t.Fatalf("single regular: %d %v", n, ok)
	}
	if n, ok := ResolveInferredSeason("2020-01-01", []SeasonAir{{Number: 0, AirDate: "2020-01-01"}}); n != 1 || !ok {
		t.Fatalf("specials only: %d %v", n, ok)
	}
}

func TestParseDataset(t *testing.T) {
	raw := []byte(`{
		"items": [
			{
				"title": "Example",
				"type": "tv",
				"begin": "2024-09-30T15:00:00.000Z",
				"sites": [
					{"site": "bangumi", "id": "412008"},
					{"site": "tmdb", "id": "movie/99"}
				]
			},
			{
				"title": "No tmdb",
				"sites": [{"site": "bangumi", "id": "1"}]
			},
			{
				"title": "Duplicate",
				"begin": "2020-01-01",
				"sites": [
					{"site": "bangumi", "id": 412008},
					{"site": "tmdb", "id": "tv/1/season/3"}
				]
			},
			{
				"title": "Inferred",
				"begin": "2010-04-01",
				"sites": [
					{"site": "bangumi", "id": "7"},
					{"site": "tmdb", "id": "tv/10826"}
				]
			}
		]
	}`)
	got, err := ParseDataset(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len %d", len(got))
	}
	first := got[412008]
	if first.TmdbMediaType != "movie" || first.TmdbID != 99 || first.Begin != "2024-10-01" || first.Title != "Example" {
		t.Fatalf("first wins and uses id prefix: %+v", first)
	}
	inferred := got[7]
	if inferred.SeasonExplicit || inferred.TmdbSeasonNumber != 1 || inferred.TmdbID != 10826 {
		t.Fatalf("inferred: %+v", inferred)
	}

	array, err := ParseDataset([]byte(`[{"title":"A","sites":[{"site":"bangumi","id":"3"},{"site":"tmdb","id":"tv/5/season/2"}]}]`))
	if err != nil {
		t.Fatal(err)
	}
	if array[3].TmdbSeasonNumber != 2 || !array[3].SeasonExplicit {
		t.Fatalf("array form: %+v", array[3])
	}
}
