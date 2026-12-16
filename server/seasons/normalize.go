package seasons

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/ReinforceZwei/anime-list-next/server/seasons/source"
)

// NormalizeTitle folds a title for identity and cross-source comparison.
// Spaces and decorative punctuation are removed; letters are lowercased.
// Long-vowel marks are kept because they distinguish Japanese titles.
func NormalizeTitle(s string) string {
	s = norm.NFKC.String(strings.TrimSpace(s))
	s = strings.ToLower(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsSpace(r) || isIgnoredPunct(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isIgnoredPunct(r rune) bool {
	switch r {
	case '!', '！', '?', '？', '·', '・', '･', '\'', '’', '`', '"', '“', '”',
		'「', '」', '『', '』', '（', '）', '(', ')', '[', ']', '【', '】',
		'～', '〜', '~', '：', ':', '；', ';', '，', ',', '。', '、':
		return true
	default:
		return false
	}
}

// EntryKey is the stable id of a lineup row inside one season. It prefers the
// Japanese title. Collisions inside the same snapshot get the source marker
// appended so the (season, entryKey) unique index still holds.
func EntryKeys(entries []source.Entry) []string {
	seen := map[string]int{}
	keys := make([]string, len(entries))
	for i, entry := range entries {
		base := NormalizeTitle(entry.TitleJP)
		if base == "" {
			base = NormalizeTitle(entry.TitleCN)
		}
		if base == "" {
			base = "untitled"
		}
		n := seen[base]
		seen[base]++
		if n == 0 {
			keys[i] = base
		} else if entry.Marker != "" {
			keys[i] = base + "~" + entry.Marker
		} else {
			keys[i] = base + "~" + itoa(n+1)
		}
	}
	return keys
}

// OfficialURL is the 动画官网 link, used as a weak identity signal when the
// title itself was renamed.
func OfficialURL(entry source.Entry) string {
	for _, link := range entry.Links {
		if strings.Contains(link.Label, "官网") || strings.Contains(link.Label, "官網") {
			return link.URL
		}
	}
	return ""
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [16]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
