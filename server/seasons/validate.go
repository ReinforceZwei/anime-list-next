package seasons

import (
	"fmt"
	"strings"

	"github.com/ReinforceZwei/anime-list-next/server/seasons/source"
)

// InvalidLineup means the parsed page must not replace the stored season.
type InvalidLineup struct {
	Reason string
}

func (e *InvalidLineup) Error() string { return e.Reason }

// Validate checks that a snapshot is safe to store.
//
// The page must be the requested season, the parsed main count must equal the
// count the page declares, every main entry needs a title and a cover, and
// the count must stay at least 80% of the count already stored. A failure
// leaves the previous good copy in place.
func Validate(requestedKey string, snap source.Snapshot, storedMain int) error {
	if snap.SeasonKey == "" || snap.SeasonKey != requestedKey {
		return &InvalidLineup{Reason: fmt.Sprintf("page is for season %q, not %s", snap.SeasonKey, requestedKey)}
	}
	var main []source.Entry
	for _, entry := range snap.Entries {
		if entry.Group == source.GroupMain {
			main = append(main, entry)
		}
	}
	if snap.DeclaredCount <= 0 {
		return &InvalidLineup{Reason: "page does not declare how many titles it lists"}
	}
	if len(main) != snap.DeclaredCount {
		return &InvalidLineup{Reason: fmt.Sprintf("parsed %d main titles but the page declares %d", len(main), snap.DeclaredCount)}
	}
	sum := 0
	for _, n := range snap.CategoryCounts {
		sum += n
	}
	if sum > 0 && sum != snap.DeclaredCount {
		return &InvalidLineup{Reason: fmt.Sprintf("category counts add up to %d, page declares %d", sum, snap.DeclaredCount)}
	}
	for _, entry := range main {
		if strings.TrimSpace(entry.TitleCN) == "" && strings.TrimSpace(entry.TitleJP) == "" {
			return &InvalidLineup{Reason: fmt.Sprintf("%s has no title", entryLabel(entry))}
		}
		if strings.TrimSpace(entry.CoverURL) == "" {
			return &InvalidLineup{Reason: fmt.Sprintf("%s has no cover", entryLabel(entry))}
		}
	}
	if storedMain > 0 && len(main)*10 < storedMain*8 {
		return &InvalidLineup{Reason: fmt.Sprintf("parsed %d main titles, under 80%% of the stored %d", len(main), storedMain)}
	}
	return nil
}

func entryLabel(entry source.Entry) string {
	if entry.Marker != "" {
		return entry.Marker
	}
	if entry.TitleCN != "" {
		return entry.TitleCN
	}
	return entry.TitleJP
}
