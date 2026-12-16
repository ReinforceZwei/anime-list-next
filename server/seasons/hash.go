package seasons

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"

	"github.com/ReinforceZwei/anime-list-next/server/seasons/source"
)

// ContentHash is a hash of the normalized lineup. Enrichment and TMDb fields
// are not included, so a Bangumi retry does not look like a source change.
func ContentHash(snap source.Snapshot) string {
	type link struct {
		Label string `json:"label"`
		URL   string `json:"url"`
	}
	type row struct {
		Order          int    `json:"order"`
		Group          string `json:"group"`
		Marker         string `json:"marker"`
		Category       string `json:"category"`
		Tags           string `json:"tags"`
		FooterKind     string `json:"footerKind"`
		TitleCN        string `json:"titleCn"`
		TitleJP        string `json:"titleJp"`
		Broadcast      string `json:"broadcast"`
		BroadcastExtra string `json:"broadcastExtra"`
		Staff          string `json:"staff"`
		Cast           string `json:"cast"`
		CoverURL       string `json:"coverUrl"`
		Links          []link `json:"links"`
	}
	rows := make([]row, 0, len(snap.Entries))
	for _, entry := range snap.Entries {
		links := make([]link, 0, len(entry.Links))
		for _, item := range entry.Links {
			links = append(links, link{Label: item.Label, URL: item.URL})
		}
		sort.Slice(links, func(i, j int) bool {
			if links[i].URL == links[j].URL {
				return links[i].Label < links[j].Label
			}
			return links[i].URL < links[j].URL
		})
		rows = append(rows, row{
			Order:          entry.Order,
			Group:          entry.Group,
			Marker:         entry.Marker,
			Category:       entry.Category,
			Tags:           entry.Tags,
			FooterKind:     entry.FooterKind,
			TitleCN:        entry.TitleCN,
			TitleJP:        entry.TitleJP,
			Broadcast:      entry.Broadcast,
			BroadcastExtra: entry.BroadcastExtra,
			Staff:          entry.Staff,
			Cast:           entry.Cast,
			CoverURL:       entry.CoverURL,
			Links:          links,
		})
	}
	payload, _ := json.Marshal(rows)
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}
