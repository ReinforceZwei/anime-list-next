package seasons

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ReinforceZwei/anime-list-next/server/seasons/source"
	"github.com/ReinforceZwei/anime-list-next/server/seasons/source/yucwiki"
)

func TestValidateFixture(t *testing.T) {
	body, err := os.ReadFile("source/yucwiki/testdata/202701.html")
	if err != nil {
		t.Fatal(err)
	}
	snap, err := yucwiki.Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate("202701", snap, 0); err != nil {
		t.Fatal(err)
	}
	if err := Validate("202701", snap, 63); err != nil {
		t.Fatal(err)
	}
	if err := Validate("202610", snap, 0); err == nil {
		t.Fatal("expected season mismatch")
	}
	if err := Validate("202701", snap, 100); err == nil {
		t.Fatal("expected 80% guard")
	}
	broken := snap
	broken.Entries = append([]source.Entry(nil), snap.Entries...)
	for i := range broken.Entries {
		if broken.Entries[i].Group == source.GroupMain && broken.Entries[i].Marker == "A01" {
			broken.Entries[i].CoverURL = ""
		}
	}
	if err := Validate("202701", broken, 0); err == nil || !strings.Contains(err.Error(), "cover") {
		t.Fatalf("expected cover error, got %v", err)
	}
}

func TestEntryKeyAndPair(t *testing.T) {
	entries := []source.Entry{
		{TitleJP: "カリスマ", TitleCN: "CHARISMA", CoverURL: "https://cdn/a.jpg", Links: []source.Link{{Label: "动画官网", URL: "https://example.com/a"}}},
		{TitleJP: "カリスマ", TitleCN: "other", Marker: "A02", CoverURL: "https://cdn/b.jpg"},
		{TitleJP: "風を継ぐもの", CoverURL: "https://cdn/c.jpg"},
	}
	keys := EntryKeys(entries)
	if keys[0] == keys[1] {
		t.Fatalf("collision not disambiguated: %v", keys)
	}
	if keys[0] != NormalizeTitle("カリスマ") {
		t.Fatalf("key %q", keys[0])
	}
	if NormalizeTitle("　ＡＢＣ ！") != "abc" {
		t.Fatalf("normalize %q", NormalizeTitle("　ＡＢＣ ！"))
	}

	incoming := []Incoming{
		{Index: 0, Key: "new-title", CoverURL: "https://cdn/c.jpg", OfficialURL: "https://example.com/c"},
		{Index: 1, Key: keys[0], CoverURL: "https://cdn/a.jpg", OfficialURL: "https://example.com/a"},
		{Index: 2, Key: "brand-new", CoverURL: "https://cdn/new.jpg", BgmID: 42},
	}
	stored := []Stored{
		{Key: keys[0], CoverURL: "https://cdn/a.jpg", OfficialURL: "https://example.com/a", BgmID: 7},
		{Key: "old-title", CoverURL: "https://cdn/c.jpg", OfficialURL: "https://example.com/old", BgmID: 9},
		{Key: "gone", CoverURL: "https://cdn/gone.jpg", BgmID: 42},
	}
	keyMatches, restIn, restSt := PairByEntryKey(incoming, stored)
	if len(keyMatches) != 1 || keyMatches[0].StoredKey != keys[0] || keyMatches[0].Reason != "entryKey" {
		t.Fatalf("key matches %#v", keyMatches)
	}
	rest, missing := PairRemainder(restIn, restSt)
	got := map[int]Match{}
	for _, m := range rest {
		got[m.IncomingIndex] = m
	}
	if got[0].Reason != "cover" || got[0].StoredKey != "old-title" {
		t.Fatalf("cover match %#v", got[0])
	}
	if got[2].Reason != "bgm" || got[2].StoredKey != "gone" {
		t.Fatalf("bgm match %#v", got[2])
	}
	if len(missing) != 0 {
		t.Fatalf("missing %#v", missing)
	}
}

func TestPairDuplicateCoverDoesNotMerge(t *testing.T) {
	incoming := []Incoming{
		{Index: 0, Key: "a", CoverURL: "https://cdn/same.jpg"},
		{Index: 1, Key: "b", CoverURL: "https://cdn/same.jpg"},
	}
	stored := []Stored{{Key: "old", CoverURL: "https://cdn/same.jpg"}}
	matches, missing := PairRemainder(incoming, stored)
	for _, m := range matches {
		if m.Reason == "cover" {
			t.Fatalf("shared cover was used: %#v", matches)
		}
	}
	if len(missing) != 1 || missing[0] != "old" {
		t.Fatalf("missing %#v", missing)
	}
}

func TestContentHashStable(t *testing.T) {
	body, err := os.ReadFile("source/yucwiki/testdata/202701.html")
	if err != nil {
		t.Fatal(err)
	}
	snap, err := yucwiki.Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	if ContentHash(snap) != ContentHash(snap) {
		t.Fatal("hash not stable")
	}
	changed := snap
	changed.Entries = append([]source.Entry(nil), snap.Entries...)
	changed.Entries[0].TitleCN = changed.Entries[0].TitleCN + "x"
	if ContentHash(changed) == ContentHash(snap) {
		t.Fatal("hash ignored a title change")
	}
}

func TestSchedule(t *testing.T) {
	dec := time.Date(2026, 12, 16, 12, 0, 0, 0, HongKong)
	targets := SyncTargets(dec)
	if strings.Join(targets, ",") != "202701,202610" {
		t.Fatalf("dec targets %v", targets)
	}
	if got := DefaultSeasonKey(dec, nil); got != "202701" {
		t.Fatalf("default %s", got)
	}
	jan := time.Date(2027, 1, 15, 8, 0, 0, 0, HongKong)
	targets = SyncTargets(jan)
	if strings.Join(targets, ",") != "202704,202701,202610" {
		t.Fatalf("jan targets %v", targets)
	}
	feb := time.Date(2027, 2, 1, 0, 0, 0, 0, HongKong)
	targets = SyncTargets(feb)
	if strings.Join(targets, ",") != "202704,202701" {
		t.Fatalf("feb targets %v", targets)
	}
	if got := DefaultSeasonKey(feb, nil); got != "202701" {
		t.Fatalf("feb default %s", got)
	}
	if !ValidSeasonKey("202701") || ValidSeasonKey("202702") || ValidSeasonKey("20271") {
		t.Fatal("key validation")
	}
}

func TestMemoryRules(t *testing.T) {
	if !MemoryApplies(MatchAuto) || !MemoryApplies(MatchNone) || !MemoryApplies("") {
		t.Fatal("expected memory to apply over an automatic or empty match")
	}
	if MemoryApplies(MatchManual) || MemoryApplies(MatchConfirmed) || MemoryApplies(MatchRejected) {
		t.Fatal("user decisions must not be replaced")
	}
	if !ProtectedMatch(MatchManual) || ProtectedMatch(MatchAuto) {
		t.Fatal("protected set")
	}
}
