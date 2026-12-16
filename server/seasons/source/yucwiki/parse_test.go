package yucwiki

import (
	"os"
	"strings"
	"testing"

	"github.com/ReinforceZwei/anime-list-next/server/seasons/source"
)

func TestParseWinter2027(t *testing.T) {
	snap := mustParse(t, "testdata/202701.html")
	if snap.SeasonKey != "202701" {
		t.Fatalf("season key %q", snap.SeasonKey)
	}
	if snap.Label != "2027年1月新番表" {
		t.Fatalf("label %q", snap.Label)
	}
	if snap.SeasonName != "冬季档" {
		t.Fatalf("season name %q", snap.SeasonName)
	}
	if snap.DeclaredCount != 63 {
		t.Fatalf("declared %d", snap.DeclaredCount)
	}
	if snap.CategoryCounts["原创动画"] != 6 || snap.CategoryCounts["漫画改编"] != 33 ||
		snap.CategoryCounts["小说改编"] != 22 || snap.CategoryCounts["游戏改编"] != 2 {
		t.Fatalf("category counts %#v", snap.CategoryCounts)
	}
	main, footer := split(snap)
	if len(main) != 63 {
		t.Fatalf("main %d", len(main))
	}
	if len(footer) != 11 {
		t.Fatalf("footer %d", len(footer))
	}
	first := main[0]
	if first.Marker != "A01" || first.TitleCN != "BanG Dream! It's MyGO!!!!! & Ave Mujica 续篇" {
		t.Fatalf("first title %#v", first)
	}
	if first.TitleJP != "BanG Dream! It's MyGO!!!!! & Ave Mujica 続編" {
		t.Fatalf("jp %q", first.TitleJP)
	}
	if first.Category != "原创动画" || first.Tags != "乐队/群像/扭曲" {
		t.Fatalf("category %q tags %q", first.Category, first.Tags)
	}
	if first.Broadcast != "1/8周五深夜" {
		t.Fatalf("broadcast %q extra %q", first.Broadcast, first.BroadcastExtra)
	}
	if !strings.Contains(first.CoverURL, "hdslb.com") {
		t.Fatalf("cover %q", first.CoverURL)
	}
	if !hasLink(first, "https://anime.bang-dream.com/mygo-avemujica/") {
		t.Fatalf("links %#v", first.Links)
	}
	if first.Staff == "" || first.Cast == "" {
		t.Fatal("expected staff and cast")
	}
	// A02 keeps the episode-count note that lives in the extra broadcast line.
	if main[1].BroadcastExtra != "(全7话)" {
		t.Fatalf("A02 extra %q", main[1].BroadcastExtra)
	}
	// A03 has an empty broadcast placeholder.
	if main[2].TitleCN != "阿卡纳迪亚" || main[2].Broadcast != "" {
		t.Fatalf("A03 %#v", main[2])
	}
	last := footer[len(footer)-1]
	if last.Marker != "X11" || last.TitleCN != "JOSEMARU" || last.FooterKind != "泡面番" {
		t.Fatalf("last footer %#v", last)
	}
	if footer[0].TitleCN != "顽皮 刀剑乱舞" || footer[0].FooterKind != "泡面番" {
		t.Fatalf("first footer %#v", footer[0])
	}
	for _, e := range main {
		if e.TitleCN == "" && e.TitleJP == "" {
			t.Fatalf("main %s has no title", e.Marker)
		}
		if e.CoverURL == "" {
			t.Fatalf("main %s has no cover", e.Marker)
		}
	}
}

func TestParseAutumn2026(t *testing.T) {
	snap := mustParse(t, "testdata/202610.html")
	if snap.SeasonKey != "202610" {
		t.Fatalf("season key %q", snap.SeasonKey)
	}
	if snap.DeclaredCount != 69 || snap.SeasonName != "秋季档" {
		t.Fatalf("declared %d name %q", snap.DeclaredCount, snap.SeasonName)
	}
	if snap.CategoryCounts["其他题材改编"] != 3 {
		t.Fatalf("counts %#v", snap.CategoryCounts)
	}
	main, footer := split(snap)
	if len(main) != 69 {
		t.Fatalf("main %d, want 69 (weekday schedule must not become entries)", len(main))
	}
	if len(footer) != 5 {
		t.Fatalf("footer %d", len(footer))
	}
	var categoryE int
	for _, e := range main {
		if strings.Contains(e.Category, "吉祥物") || strings.Contains(e.Category, "绘本") {
			categoryE++
		}
		if e.TitleCN == "" && e.TitleJP == "" {
			t.Fatalf("main %s has no title", e.Marker)
		}
		if e.CoverURL == "" {
			t.Fatalf("main %s has no cover", e.Marker)
		}
		// The weekday grid uses different class names; none of those titles
		// should be parsed as a second copy of a main entry.
		if e.Group != source.GroupMain {
			t.Fatalf("group %s", e.Group)
		}
	}
	if categoryE != 3 {
		t.Fatalf("category E entries %d", categoryE)
	}
	if main[0].Marker != "A01" {
		t.Fatalf("first marker %s", main[0].Marker)
	}
}

func TestParseRejectsEmpty(t *testing.T) {
	_, err := Parse([]byte("<html><body><p>nothing here</p></body></html>"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func mustParse(t *testing.T, path string) source.Snapshot {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func split(snap source.Snapshot) (main, footer []source.Entry) {
	for _, e := range snap.Entries {
		switch e.Group {
		case source.GroupMain:
			main = append(main, e)
		case source.GroupFooter:
			footer = append(footer, e)
		}
	}
	return main, footer
}

func hasLink(e source.Entry, url string) bool {
	for _, l := range e.Links {
		if l.URL == url {
			return true
		}
	}
	return false
}
