package seasons

// Incoming is one newly parsed row prepared for identity matching.
type Incoming struct {
	Index       int
	Key         string
	CoverURL    string
	OfficialURL string
	BgmID       int
}

// Stored is the identity of a row already in the database.
type Stored struct {
	Key         string
	CoverURL    string
	OfficialURL string
	BgmID       int
}

// Match links a parsed row to an existing row. StoredKey is empty when the
// parsed row is new.
type Match struct {
	IncomingIndex int
	StoredKey     string
	Reason        string
}

// PairByEntryKey matches on the normalized Japanese title. Everything left
// over is returned so the caller can fill Bangumi ids before the weaker signals.
func PairByEntryKey(incoming []Incoming, stored []Stored) (matches []Match, restIn []Incoming, restSt []Stored) {
	used := map[string]bool{}
	byKey := map[string]Stored{}
	for _, row := range stored {
		if row.Key == "" {
			continue
		}
		if _, exists := byKey[row.Key]; exists {
			continue
		}
		byKey[row.Key] = row
	}
	for _, row := range incoming {
		if st, ok := byKey[row.Key]; ok && !used[st.Key] {
			used[st.Key] = true
			matches = append(matches, Match{IncomingIndex: row.Index, StoredKey: st.Key, Reason: "entryKey"})
			continue
		}
		restIn = append(restIn, row)
	}
	for _, row := range stored {
		if !used[row.Key] {
			restSt = append(restSt, row)
		}
	}
	return matches, restIn, restSt
}

// PairRemainder matches renamed titles. Bangumi id wins over the cover URL,
// which wins over the official site. A signal is used only when it is unique
// on both sides, so a shared placeholder image cannot merge two shows.
func PairRemainder(incoming []Incoming, stored []Stored) (matches []Match, missingKeys []string) {
	restIn := append([]Incoming(nil), incoming...)
	restSt := append([]Stored(nil), stored...)
	for _, step := range []struct {
		reason string
		in     func(Incoming) string
		st     func(Stored) string
	}{
		{"bgm", func(r Incoming) string { return idString(r.BgmID) }, func(r Stored) string { return idString(r.BgmID) }},
		{"cover", func(r Incoming) string { return r.CoverURL }, func(r Stored) string { return r.CoverURL }},
		{"official", func(r Incoming) string { return r.OfficialURL }, func(r Stored) string { return r.OfficialURL }},
	} {
		var nextIn []Incoming
		used := map[string]bool{}
		stUnique := uniqueStored(restSt, step.st)
		inCount := map[string]int{}
		for _, row := range restIn {
			if v := step.in(row); v != "" {
				inCount[v]++
			}
		}
		for _, row := range restIn {
			v := step.in(row)
			st, ok := stUnique[v]
			if v == "" || inCount[v] != 1 || !ok || used[st.Key] {
				nextIn = append(nextIn, row)
				continue
			}
			used[st.Key] = true
			matches = append(matches, Match{IncomingIndex: row.Index, StoredKey: st.Key, Reason: step.reason})
		}
		var nextSt []Stored
		for _, row := range restSt {
			if !used[row.Key] {
				nextSt = append(nextSt, row)
			}
		}
		restIn = nextIn
		restSt = nextSt
	}
	for _, row := range restIn {
		matches = append(matches, Match{IncomingIndex: row.Index, Reason: "new"})
	}
	for _, row := range restSt {
		missingKeys = append(missingKeys, row.Key)
	}
	return matches, missingKeys
}

func uniqueStored(rows []Stored, get func(Stored) string) map[string]Stored {
	count := map[string]int{}
	for _, row := range rows {
		if v := get(row); v != "" {
			count[v]++
		}
	}
	out := map[string]Stored{}
	for _, row := range rows {
		v := get(row)
		if v != "" && count[v] == 1 {
			out[v] = row
		}
	}
	return out
}

func idString(id int) string {
	if id <= 0 {
		return ""
	}
	return itoa(id)
}
