package seasons

// Match statuses. confirmed, manual, and rejected are user decisions and are
// never replaced by an automatic TMDb search.
const (
	MatchAuto      = "auto"
	MatchConfirmed = "confirmed"
	MatchManual    = "manual"
	MatchNone      = "none"
	MatchRejected  = "rejected"

	OriginAuto   = "auto"
	OriginUser   = "user"
	OriginMemory = "memory"
)

// Memory is a TMDb match the user chose, remembered by Bangumi subject id so
// a later season of the same subject can reuse it. The same Bangumi id is the
// same work, so the stored TMDb id and season number are copied as-is rather
// than incremented.
type Memory struct {
	BgmID            int
	TmdbMediaType    string
	TmdbID           int
	TmdbSeasonNumber int
	MatchStatus      string
}

// MemoryApplies reports whether an automatic step may still set this entry's
// match. A remembered manual match may replace a fresh automatic guess, and
// must not replace a choice already stored on the entry.
func MemoryApplies(matchStatus string) bool {
	switch matchStatus {
	case "", MatchNone, MatchAuto:
		return true
	default:
		return false
	}
}

// ProtectedMatch is a user decision automatic matching must leave alone.
func ProtectedMatch(matchStatus string) bool {
	switch matchStatus {
	case MatchConfirmed, MatchManual, MatchRejected:
		return true
	default:
		return false
	}
}
