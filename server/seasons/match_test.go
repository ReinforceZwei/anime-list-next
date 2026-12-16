package seasons

import (
	"testing"
	"time"
)

func TestPickSubject(t *testing.T) {
	start := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	subjects := []Subject{
		{ID: 1, Name: "別の作品", NameCN: "别的", Date: "2027-01-01"},
		{ID: 2, Name: "アルカナディア", NameCN: "阿卡纳迪亚", Summary: "概要", Date: "2027-01-10"},
	}
	got, ok := PickSubject("アルカナディア", "阿卡纳迪亚", start, subjects)
	if !ok || got.ID != 2 {
		t.Fatalf("got %#v ok %v", got, ok)
	}
	if _, ok := PickSubject("存在しない", "没有", start, subjects); ok {
		t.Fatal("expected no match")
	}
}

func TestChooseSeason(t *testing.T) {
	start := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	num, ok := ChooseSeason(start, []SeasonChoice{
		{Number: 0, EpisodeCount: 12, AirDate: "2024-01-01"},
		{Number: 1, EpisodeCount: 12, AirDate: "2027-01-08"},
		{Number: 2, EpisodeCount: 12, AirDate: "2028-01-01"},
	})
	if !ok || num != 1 {
		t.Fatalf("got %d %v", num, ok)
	}
	num, ok = ChooseSeason(start, []SeasonChoice{
		{Number: 1, EpisodeCount: 12, AirDate: "2024-01-01"},
		{Number: 2, EpisodeCount: 12, AirDate: "2025-01-01"},
	})
	if ok {
		t.Fatalf("ambiguous seasons should not auto-match, got %d", num)
	}
	num, ok = ChooseSeason(start, []SeasonChoice{{Number: 1, EpisodeCount: 10}})
	if !ok || num != 1 {
		t.Fatalf("single season %d %v", num, ok)
	}
}

func TestScoreTitle(t *testing.T) {
	if ScoreTitle("カリスマ", "CHARISMA", "卡里斯玛", "カリスマ") < 0.9 {
		t.Fatal("expected exact japanese match")
	}
	if ScoreTitle("カリスマ", "CHARISMA", "Something Else", "別") != 0 {
		t.Fatal("expected no score")
	}
}
