// Package yucwiki parses 長門番堂 (yuc.wiki) season pages.
// This package is the only place that knows that site's markup.
package yucwiki

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/ReinforceZwei/anime-list-next/server/seasons/source"
)

var (
	markerRe   = regexp.MustCompile(`<!--\s*#([A-Z]\d{2,3})\s*-->`)
	titleRe    = regexp.MustCompile(`(?i)<title>\s*([^<|]+)`)
	tagRe      = regexp.MustCompile(`<[^>]*>`)
	declaredRe = regexp.MustCompile(`共收录\s*(\d+)\s*部`)
	seasonNmRe = regexp.MustCompile(`本期\s*(\S+?档)`)
	categoryRe = regexp.MustCompile(`([^\s×xX]+)\s*[×xX]\s*(\d+)`)
)

// Parse reads one saved or fetched season HTML page into a normalized snapshot.
// Entries are split on the source's marker comments (<!--#A01-->) rather than
// the DOM tree, because the page leaves the intro <p> unclosed and a strict
// tree walk drops the cards that follow it.
func Parse(body []byte) (source.Snapshot, error) {
	var snap source.Snapshot
	snap.CategoryCounts = map[string]int{}
	snap.SeasonKey = seasonKey(body)
	snap.Label = pageTitle(body)
	if snap.SeasonKey != "" {
		snap.SourceURL = "https://yuc.wiki/" + snap.SeasonKey + "/"
	}

	marks := markerRe.FindAllSubmatchIndex(body, -1)
	fillIntro(&snap, introText(body))

	footerAt := bytes.Index(body, []byte("future_intro"))
	order := 1
	for i, loc := range marks {
		if footerAt >= 0 && loc[0] > footerAt {
			continue
		}
		end := len(body)
		if i+1 < len(marks) {
			end = marks[i+1][0]
		}
		if footerAt >= 0 && footerAt < end {
			end = footerAt
		}
		entry := parseMain(body[loc[1]:end])
		entry.Marker = string(body[loc[2]:loc[3]])
		entry.Group = source.GroupMain
		entry.Order = order
		order++
		snap.Entries = append(snap.Entries, entry)
	}

	if footerAt >= 0 {
		footer := body[footerAt:]
		if j := bytes.Index(footer, []byte("post-copyright")); j > 0 {
			footer = footer[:j]
		}
		n := 1
		for _, block := range footerBlocks(footer) {
			entry := parseFooter(block)
			if entry.TitleCN == "" && entry.TitleJP == "" {
				continue
			}
			entry.Group = source.GroupFooter
			entry.Marker = fmt.Sprintf("X%02d", n)
			entry.Order = order
			n++
			order++
			snap.Entries = append(snap.Entries, entry)
		}
	}

	if snap.DeclaredCount == 0 && countGroup(snap.Entries, source.GroupMain) == 0 {
		return snap, fmt.Errorf("yuc.wiki page has no season lineup")
	}
	return snap, nil
}

// introText reads the lineup summary. The meta description is plain text and
// appears before the styled intro, so the first "共收录" is enough; tags are
// stripped in case a later page only has the styled copy.
func introText(body []byte) string {
	i := bytes.Index(body, []byte("共收录"))
	if i < 0 {
		return ""
	}
	start := i - 80
	if start < 0 {
		start = 0
	}
	end := i + 500
	if end > len(body) {
		end = len(body)
	}
	return html.UnescapeString(tagRe.ReplaceAllString(string(body[start:end]), " "))
}

func fillIntro(snap *source.Snapshot, text string) {
	flat := strings.Join(strings.Fields(text), " ")
	if m := declaredRe.FindStringSubmatch(flat); len(m) == 2 {
		fmt.Sscanf(m[1], "%d", &snap.DeclaredCount)
	}
	if m := seasonNmRe.FindStringSubmatch(flat); len(m) == 2 {
		snap.SeasonName = m[1]
	}
	for _, m := range categoryRe.FindAllStringSubmatch(flat, -1) {
		var n int
		fmt.Sscanf(m[2], "%d", &n)
		if m[1] != "" && n > 0 {
			snap.CategoryCounts[m[1]] = n
		}
	}
}

func seasonKey(body []byte) string {
	// Prefer the canonical / og:url path. The first 20xxxx path on the page is
	// the season; later nav links point at neighbouring seasons.
	canonical := regexp.MustCompile(`(?i)rel="canonical"[^>]*href="([^"]+)"`)
	if m := canonical.FindSubmatch(body); len(m) == 2 {
		if key := pathSeason(string(m[1])); key != "" {
			return key
		}
	}
	og := regexp.MustCompile(`(?i)property="og:url"[^>]*content="([^"]+)"`)
	if m := og.FindSubmatch(body); len(m) == 2 {
		if key := pathSeason(string(m[1])); key != "" {
			return key
		}
	}
	return ""
}

func pathSeason(raw string) string {
	m := regexp.MustCompile(`/(20\d{4})/?`).FindStringSubmatch(raw)
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

func pageTitle(body []byte) string {
	m := titleRe.FindSubmatch(body)
	if len(m) != 2 {
		return ""
	}
	return oneLine(string(m[1]))
}

func parseMain(fragment []byte) source.Entry {
	var entry source.Entry
	seen := map[string]bool{}
	for _, n := range fragmentNodes(fragment) {
		walk(n, func(c *html.Node) {
			if c.Type != html.ElementNode {
				return
			}
			switch {
			case c.Data == "img" && entry.CoverURL == "":
				entry.CoverURL = absoluteCover(firstNonEmpty(attr(c, "data-src"), attr(c, "src")))
			case c.Data == "p" && hasClassPrefix(c, "title_cn"):
				entry.TitleCN = oneLine(textOf(c))
			case c.Data == "p" && hasClassPrefix(c, "title_jp"):
				entry.TitleJP = oneLine(textOf(c))
			case c.Data == "td" && hasClassPrefix(c, "type_tag"):
				entry.Tags = oneLine(textOf(c))
			case c.Data == "td" && hasClassPrefix(c, "type_"):
				entry.Category = compact(textOf(c))
			case c.Data == "td" && hasClassPrefix(c, "staff"):
				entry.Staff = cleanBlock(textOf(c))
			case c.Data == "td" && hasClassPrefix(c, "cast"):
				entry.Cast = cleanBlock(textOf(c))
			case c.Data == "p" && hasClassPrefix(c, "broadcast_ex"):
				entry.BroadcastExtra = oneLine(textOf(c))
			case c.Data == "p" && hasClassPrefix(c, "broadcast"):
				entry.Broadcast = oneLine(textOf(c))
			case c.Data == "a":
				href := strings.TrimSpace(attr(c, "href"))
				label := oneLine(textOf(c))
				if !validLink(href, label) || seen[href] {
					return
				}
				seen[href] = true
				entry.Links = append(entry.Links, source.Link{Label: label, URL: href})
			}
		})
	}
	return entry
}

func parseFooter(block *html.Node) source.Entry {
	var entry source.Entry
	walk(block, func(c *html.Node) {
		if c.Type != html.ElementNode {
			return
		}
		switch {
		case c.Data == "img" && entry.CoverURL == "" && hasAncestorClass(c, "future_div"):
			entry.CoverURL = absoluteCover(firstNonEmpty(attr(c, "data-src"), attr(c, "src")))
		case hasClassPrefix(c, "future_type"):
			entry.Category = compact(textOf(c))
		case hasClassPrefix(c, "future_date"):
			entry.FooterKind = oneLine(textOf(c))
		case hasClassPrefix(c, "future_title"):
			entry.TitleCN = oneLine(textOf(c))
		}
	})
	return entry
}

func footerBlocks(fragment []byte) []*html.Node {
	var blocks []*html.Node
	for _, n := range fragmentNodes(fragment) {
		walk(n, func(c *html.Node) {
			if c.Type == html.ElementNode && hasClassPrefix(c, "future_div") && c.Parent != nil {
				// The card is the float wrapper that contains future_div, so
				// title and kind stay together. Fall back to the div itself.
				block := c.Parent
				if !descendantHasClass(block, "future_title") {
					block = c
				}
				if !containsNode(blocks, block) {
					blocks = append(blocks, block)
				}
			}
		})
	}
	return blocks
}

func fragmentNodes(fragment []byte) []*html.Node {
	ctx := &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"}
	nodes, err := html.ParseFragment(bytes.NewReader(fragment), ctx)
	if err != nil {
		return nil
	}
	return nodes
}

func countGroup(entries []source.Entry, group string) int {
	n := 0
	for _, e := range entries {
		if e.Group == group {
			n++
		}
	}
	return n
}

func containsNode(nodes []*html.Node, target *html.Node) bool {
	for _, n := range nodes {
		if n == target {
			return true
		}
	}
	return false
}

func walk(n *html.Node, fn func(*html.Node)) {
	if n == nil {
		return
	}
	fn(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, fn)
	}
}

func hasClassPrefix(n *html.Node, prefix string) bool {
	for _, class := range classes(n) {
		if strings.HasPrefix(class, prefix) {
			return true
		}
	}
	return false
}

func descendantHasClass(n *html.Node, prefix string) bool {
	found := false
	walk(n, func(c *html.Node) {
		if !found && c.Type == html.ElementNode && hasClassPrefix(c, prefix) {
			found = true
		}
	})
	return found
}

func hasAncestorClass(n *html.Node, prefix string) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if hasClassPrefix(p, prefix) {
			return true
		}
	}
	return false
}

func classes(n *html.Node) []string {
	for _, a := range n.Attr {
		if a.Key == "class" {
			return strings.Fields(a.Val)
		}
	}
	return nil
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func textOf(n *html.Node) string {
	var b strings.Builder
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		switch n.Type {
		case html.TextNode:
			b.WriteString(n.Data)
		case html.ElementNode:
			if n.Data == "br" {
				b.WriteByte('\n')
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				visit(c)
			}
		}
	}
	visit(n)
	return b.String()
}

func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\u3000", " ")
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return strings.Join(strings.Fields(s), " ")
}

func compact(s string) string {
	return strings.ReplaceAll(oneLine(s), " ", "")
}

func cleanBlock(s string) string {
	s = strings.ReplaceAll(s, "\u3000", " ")
	s = strings.ReplaceAll(s, "\u00a0", " ")
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func validLink(href, label string) bool {
	if label == "" {
		return false
	}
	return strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://")
}

func absoluteCover(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "//") {
		return "https:" + raw
	}
	return raw
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
