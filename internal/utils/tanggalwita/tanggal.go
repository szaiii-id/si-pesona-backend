package tanggalwita

import "time"

const defaultLocation = "Asia/Makassar"

// Location returns the configured office timezone, falling back to WITA.
func Location() *time.Location {
	if loc, err := time.LoadLocation(defaultLocation); err == nil {
		return loc
	}
	return time.FixedZone("WITA", 8*60*60)
}

// Today returns the current calendar date in WITA.
func Today() time.Time {
	now := time.Now().In(Location())
	return Date(now.Year(), now.Month(), now.Day())
}

// Date constructs a date-only value in the office timezone.
func Date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, Location())
}

// ParseDate parses a YYYY-MM-DD value into a calendar date in WITA.
func ParseDate(raw string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02", raw, Location())
	if err != nil {
		return time.Time{}, err
	}
	return Date(t.Year(), t.Month(), t.Day()), nil
}

// Normalize converts an arbitrary time into a WITA calendar date.
func Normalize(t time.Time) time.Time {
	local := t.In(Location())
	return Date(local.Year(), local.Month(), local.Day())
}

// IsBefore reports whether date a is before b on calendar-day basis.
func IsBefore(a, b time.Time) bool {
	return Normalize(a).Before(Normalize(b))
}

// IsAfter reports whether date a is after b on calendar-day basis.
func IsAfter(a, b time.Time) bool {
	return Normalize(a).After(Normalize(b))
}

// Equal reports whether two dates are the same WITA calendar day.
func Equal(a, b time.Time) bool {
	return Normalize(a).Equal(Normalize(b))
}
