package seasons

import "time"

// HongKong is the clock used for the daily sync and for deciding which
// seasons are current. PocketBase cron defaults to UTC; the job expression
// is interpreted in this zone instead (see Register).
var HongKong = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Hong_Kong")
	if err != nil {
		return time.FixedZone("HKT", 8*60*60)
	}
	return loc
}()

// Season is a broadcast quarter. Month is 1, 4, 7, or 10.
type Season struct {
	Year  int
	Month int
}

func (s Season) Key() string {
	return itoa4(s.Year) + itoa2(s.Month)
}

func (s Season) Start(loc *time.Location) time.Time {
	if loc == nil {
		loc = HongKong
	}
	return time.Date(s.Year, time.Month(s.Month), 1, 0, 0, 0, 0, loc)
}

func (s Season) Next() Season {
	if s.Month >= 10 {
		return Season{Year: s.Year + 1, Month: 1}
	}
	return Season{Year: s.Year, Month: s.Month + 3}
}

func (s Season) Prev() Season {
	if s.Month <= 1 {
		return Season{Year: s.Year - 1, Month: 10}
	}
	return Season{Year: s.Year, Month: s.Month - 3}
}

func (s Season) Label() string {
	name := map[int]string{1: "冬季", 4: "春季", 7: "夏季", 10: "秋季"}[s.Month]
	return itoa(s.Year) + "年" + itoa(s.Month) + "月新番（" + name + "）"
}

// CurrentSeason is the quarter that contains t, in Hong Kong time.
func CurrentSeason(t time.Time) Season {
	t = t.In(HongKong)
	month := int(t.Month())
	start := ((month-1)/3)*3 + 1
	return Season{Year: t.Year(), Month: start}
}

// SyncTargets are the season keys a daily run should check, newest first:
// the upcoming season (a 404 means it is not published yet), the current
// season, and the previous season until one calendar month after it ends.
func SyncTargets(now time.Time) []string {
	now = now.In(HongKong)
	current := CurrentSeason(now)
	keys := []string{current.Next().Key(), current.Key()}
	previous := current.Prev()
	// previous ends as the next season starts; keep checking through the
	// end of the following month. Winter (ends 31 Mar) is checked through 30 Apr.
	cutoff := previous.Next().Start(HongKong).AddDate(0, 1, 0)
	if now.Before(cutoff) {
		keys = append(keys, previous.Key())
	}
	return keys
}

// DefaultSeasonKey is the page to open. A season already stored successfully
// wins. Otherwise the upcoming season is used during the 45 days before it
// starts, which is when 長門番堂 usually publishes the new page.
func DefaultSeasonKey(now time.Time, syncedOK map[string]bool) string {
	now = now.In(HongKong)
	current := CurrentSeason(now)
	upcoming := current.Next()
	if syncedOK[upcoming.Key()] {
		return upcoming.Key()
	}
	if syncedOK[current.Key()] {
		return current.Key()
	}
	start := upcoming.Start(HongKong)
	if now.Before(start) && start.Sub(now) <= 45*24*time.Hour {
		return upcoming.Key()
	}
	return current.Key()
}

// ValidSeasonKey reports whether key is YYYYMM for a real quarter.
func ValidSeasonKey(key string) bool {
	if len(key) != 6 {
		return false
	}
	for _, r := range key {
		if r < '0' || r > '9' {
			return false
		}
	}
	switch key[4:] {
	case "01", "04", "07", "10":
		return true
	default:
		return false
	}
}

// ParseSeasonKey splits a valid key. The ok result is false otherwise.
func ParseSeasonKey(key string) (Season, bool) {
	if !ValidSeasonKey(key) {
		return Season{}, false
	}
	return Season{Year: atoi(key[:4]), Month: atoi(key[4:])}, true
}

func itoa4(n int) string {
	return string([]byte{
		byte('0' + n/1000%10),
		byte('0' + n/100%10),
		byte('0' + n/10%10),
		byte('0' + n%10),
	})
}

func itoa2(n int) string {
	return string([]byte{byte('0' + n/10%10), byte('0' + n%10)})
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		n = n*10 + int(r-'0')
	}
	return n
}
