package funcs

import (
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/JFAexe/pkg/cache"
	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

// TimeLayouts maps shortcut names to the time layouts used by the time functions.
var TimeLayouts = map[string]string{
	"ansic":       time.ANSIC,       // Mon Jan _2 15:04:05 2006
	"unixdate":    time.UnixDate,    // Mon Jan _2 15:04:05 MST 2006
	"rubydate":    time.RubyDate,    // Mon Jan 02 15:04:05 -0700 2006
	"rfc822":      time.RFC822,      // 02 Jan 06 15:04 MST
	"rfc822z":     time.RFC822Z,     // 02 Jan 06 15:04 -0700
	"rfc850":      time.RFC850,      // Monday, 02-Jan-06 15:04:05 MST
	"rfc1123":     time.RFC1123,     // Mon, 02 Jan 2006 15:04:05 MST
	"rfc1123z":    time.RFC1123Z,    // Mon, 02 Jan 2006 15:04:05 -0700
	"rfc3339":     time.RFC3339,     // 2006-01-02T15:04:05Z07:00
	"rfc3339nano": time.RFC3339Nano, // 2006-01-02T15:04:05.999999999Z07:00
	"kitchen":     time.Kitchen,     // 3:04PM
	"stamp":       time.Stamp,       // Jan _2 15:04:05
	"datetime":    time.DateTime,    // 2006-01-02 15:04:05
	"date":        time.DateOnly,    // 2006-01-02
	"time":        time.TimeOnly,    // 15:04:05
}

var locationCache cache.Cache[string, *time.Location]

// TimeZone describes a fixed time zone by its name and UTC offset.
type TimeZone struct {
	// Name is the zone abbreviation, e.g. MSK.
	Name string `json:"name" yaml:"name" toml:"name"`
	// Offset is the seconds east of UTC.
	Offset int `json:"offset" yaml:"offset" toml:"offset"`
}

// String renders the zone as Name followed by the signed offset,
// e.g. MSK+03:00.
func (z TimeZone) String() string {
	var (
		sign    = "+"
		seconds = z.Offset
	)

	if seconds < 0 {
		sign = "-"
		seconds = -seconds
	}

	s := fmt.Sprintf("%s%s%02d:%02d", z.Name, sign, seconds/3600, seconds%3600/60)

	if sec := seconds % 60; sec != 0 {
		s += fmt.Sprintf(":%02d", sec)
	}

	return s
}

// TimeNamespace returns a function map exposing the [Time] namespace
// as "time".
func TimeNamespace() template.FuncMap {
	return template.FuncMap{
		"time": Namespace[Time](),
	}
}

// TimeFunctions returns a function map binding every [Time] method under
// the "time" prefix.
func TimeFunctions() template.FuncMap {
	return NamespaceFunctions[Time]("time")
}

// Time provides functions for parsing, formatting and converting
// times.
//
// Arguments are converted with [convert.ToTime]: times, Unix seconds,
// integers and strings in common layouts are accepted, invalid input
// yields the zero time rather than an error.
//
// Layout arguments accept either a Go reference layout or a shortcut
// name from [TimeLayouts], e.g. "date" for 2006-01-02.
type Time struct{}

// Now returns the current local time.
//
// Signatures:
//
//	( ) -> time.Time
//
// Examples:
//
//	Time.Now -> 2006-01-02 15:04:05.123456789 +0300 MSK
func (Time) Now() time.Time {
	return time.Now()
}

// Parse parses the piped value according to the layout.
//
// The layout may be a Go reference layout or a name from [TimeLayouts].
//
// Returns an error when the value does not match the layout.
//
// Signatures:
//
//	( layout any, value any ) -> time.Time
//
// Examples:
//
//	Time.Parse "date" "2025-06-01" -> 2025-06-01 00:00:00 +0000 UTC
//	"2025-06-01" | Time.Parse "date" -> 2025-06-01 00:00:00 +0000 UTC
//	Time.Parse "2006-01-02" "2025-06-01" -> 2025-06-01 00:00:00 +0000 UTC
func (Time) Parse(layout, value any) (time.Time, error) {
	if l, ok := TimeLayouts[normalizeString(layout)]; ok {
		layout = l
	}

	return time.Parse(convert.ToString(layout), convert.ToString(value))
}

// In converts the piped time to the given location.
//
// The zone is an IANA name such as "Europe/Moscow", "UTC" or
// "Local", or a *TimeZone built by [Time.CustomZone].
// Unknown zones are an error.
//
// Signatures:
//
//	( zone any, value any ) -> time.Time
//
// Examples:
//
//	Time.In "Europe/Moscow" ( Time.Parse "date" "2025-06-01" ) -> 2025-06-01 03:00:00 +0300 MSK
func (Time) In(zone, value any) (time.Time, error) {
	loc, err := timeCachedLocation(zone)
	if err != nil {
		return time.Time{}, err
	}

	return convert.ToTime(value).In(loc), nil
}

// ParseIn parses the piped value according to the layout, using
// the given location when the value does not specify its own.
//
// Returns an error when the value does not match the layout.
//
// Signatures:
//
//	( layout any, zone any, value any ) -> time.Time
//
// Examples:
//
//	Time.ParseIn "date" "Europe/Moscow" "2025-06-01" -> 2025-06-01 00:00:00 +0300 MSK
func (Time) ParseIn(layout, zone, value any) (time.Time, error) {
	if l, ok := TimeLayouts[normalizeString(layout)]; ok {
		layout = l
	}

	loc, err := timeCachedLocation(zone)
	if err != nil {
		return time.Time{}, err
	}

	return time.ParseInLocation(convert.ToString(layout), convert.ToString(value), loc)
}

// Offset shifts the piped time by the given duration.
//
// The offset accepts duration strings such as "1h30m", integer
// nanoseconds and float seconds.
//
// Signatures:
//
//	( offset any, value any ) -> time.Time
//
// Examples:
//
//	Time.Offset "1h30m" ( Time.Parse "date" "2025-06-01" ) -> 2025-06-01 01:30:00 +0000 UTC
//	Time.Offset "-24h" ( Time.Parse "date" "2025-06-01" ) -> 2025-05-31 00:00:00 +0000 UTC
func (Time) Offset(offset, value any) time.Time {
	return convert.ToTime(value).Add(convert.ToDuration(offset))
}

// Truncate rounds the piped time down to a multiple of step
// since the zero time.
//
// Signatures:
//
//	( step any, value any ) -> time.Time
//
// Examples:
//
//	Time.Truncate "1h" ( Time.Parse "datetime" "2025-06-01 12:34:56" ) -> 2025-06-01 12:00:00 +0000 UTC
func (Time) Truncate(step, value any) time.Time {
	return convert.ToTime(value).Truncate(convert.ToDuration(step))
}

// Round rounds the piped time to the nearest multiple of step.
//
// Signatures:
//
//	( step any, value any ) -> time.Time
//
// Examples:
//
//	Time.Round "1h" ( Time.Parse "datetime" "2025-06-01 12:34:56" ) -> 2025-06-01 13:00:00 +0000 UTC
func (Time) Round(step, value any) time.Time {
	return convert.ToTime(value).Round(convert.ToDuration(step))
}

// UTC converts the piped time to the UTC location.
//
// Signatures:
//
//	( value any ) -> time.Time
//
// Examples:
//
//	Time.UTC ( Time.Parse "datetime" "2025-06-01 12:00:00" ) -> 2025-06-01 12:00:00 +0000 UTC
func (Time) UTC(value any) time.Time {
	return convert.ToTime(value).UTC()
}

// Local converts the piped time to the local location.
//
// Signatures:
//
//	( value any ) -> time.Time
//
// Examples:
//
//	Time.Local ( Time.Parse "date" "2025-06-01" ) -> 2025-06-01 03:00:00 +0300 MSK
func (Time) Local(value any) time.Time {
	return convert.ToTime(value).Local()
}

// IsZero reports whether the piped time is the zero time,
// usually the result of an invalid conversion.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Time.IsZero ( Time.Parse "date" "2025-06-01" ) -> false
//	Time.IsZero "not a time" -> true
func (Time) IsZero(value any) bool {
	return convert.ToTime(value).IsZero()
}

// IsAfter reports whether the piped time is after other.
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	Time.IsAfter ( Time.Parse "date" "2025-01-01" ) ( Time.Parse "date" "2025-06-01" ) -> true
func (Time) IsAfter(other, value any) bool {
	return convert.ToTime(value).After(convert.ToTime(other))
}

// IsBefore reports whether the piped time is before other.
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	Time.IsBefore ( Time.Parse "date" "2025-01-01" ) ( Time.Parse "date" "2025-06-01" ) -> false
//	"2025-06-01" | Time.IsBefore ( Time.Parse "date" "2025-01-01" ) -> false
func (Time) IsBefore(other, value any) bool {
	return convert.ToTime(value).Before(convert.ToTime(other))
}

// IsEqual reports whether the piped time and other represent
// the same instant.
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	Time.IsEqual ( Time.Parse "date" "2025-06-01" ) ( Time.Parse "date" "2025-06-01" ) -> true
func (Time) IsEqual(other, value any) bool {
	return convert.ToTime(value).Equal(convert.ToTime(other))
}

// CustomZone returns a fixed zone with the given offset in seconds
// east of UTC and the given name.
//
// Signatures:
//
//	( offset int, name any ) -> *TimeZone
//
// Examples:
//
//	Time.CustomZone 10800 "MSK" -> MSK+03:00
//	Time.CustomZone -18000 "EST" -> EST-05:00
func (Time) CustomZone(offset, name any) *TimeZone {
	return &TimeZone{
		Name:   convert.ToString(name),
		Offset: convert.ToInt(offset),
	}
}

// LocalZone returns the zone of the current local time.
//
// Signatures:
//
//	( ) -> *TimeZone
//
// Examples:
//
//	Time.LocalZone -> MSK+03:00
func (Time) LocalZone() *TimeZone {
	name, offset := time.Now().Zone()

	return &TimeZone{
		Name:   name,
		Offset: offset,
	}
}

// Zone returns the zone of the piped time.
//
// Signatures:
//
//	( value any ) -> *TimeZone
//
// Examples:
//
//	Time.Zone ( Time.In "Europe/Moscow" ( Time.Parse "date" "2025-06-01" ) ) -> MSK+03:00
func (Time) Zone(value any) *TimeZone {
	name, offset := convert.ToTime(value).Zone()

	return &TimeZone{
		Name:   name,
		Offset: offset,
	}
}

// Format formats the piped time according to the layout.
//
// The layout may be a Go reference layout or a name from [TimeLayouts].
//
// Signatures:
//
//	( layout any, value any ) -> string
//
// Examples:
//
//	Time.Format "date" ( Time.Parse "datetime" "2025-06-01 12:00:00" ) -> 2025-06-01
//	Time.Format "15:04" ( Time.Parse "datetime" "2025-06-01 12:34:56" ) -> 12:34
func (Time) Format(layout, value any) string {
	if l, ok := TimeLayouts[normalizeString(layout)]; ok {
		layout = l
	}

	return convert.ToTime(value).Format(convert.ToString(layout))
}

// ToString returns the piped time formatted as RFC 3339.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Time.ToString ( Time.Parse "datetime" "2025-06-01 12:00:00" ) -> 2025-06-01T12:00:00Z
func (Time) ToString(value any) string {
	return convert.ToTime(value).Format(time.RFC3339)
}

// ToUnix returns the piped time as Unix seconds.
//
// Signatures:
//
//	( value any ) -> int64
//
// Examples:
//
//	Time.ToUnix ( Time.Parse "date" "2025-06-01" ) -> 1748736000
func (Time) ToUnix(value any) int64 {
	return convert.ToTime(value).Unix()
}

// AsTime returns the time part of the piped time as HH:MM:SS.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Time.AsTime ( Time.Parse "datetime" "2025-06-01 12:34:56" ) -> 12:34:56
func (Time) AsTime(value any) string {
	return convert.ToTime(value).Format(time.TimeOnly)
}

// AsDate returns the date part of the piped time as YYYY-MM-DD.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Time.AsDate ( Time.Parse "datetime" "2025-06-01 12:34:56" ) -> 2025-06-01
func (Time) AsDate(value any) string {
	return convert.ToTime(value).Format(time.DateOnly)
}

// AsDateTime returns the piped time as YYYY-MM-DD HH:MM:SS.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Time.AsDateTime ( Time.Parse "date" "2025-06-01" ) -> 2025-06-01 00:00:00
func (Time) AsDateTime(value any) string {
	return convert.ToTime(value).Format(time.DateTime)
}

// Difference returns the duration from other to the piped time.
//
// Signatures:
//
//	( other any, value any ) -> time.Duration
//
// Examples:
//
//	Time.Difference ( Time.Parse "date" "2025-06-01" ) ( Time.Parse "date" "2025-06-02" ) -> 24h0m0s
func (Time) Difference(other, value any) time.Duration {
	return convert.ToTime(value).Sub(convert.ToTime(other))
}

// Since returns the duration elapsed since the piped time.
//
// Signatures:
//
//	( value any ) -> time.Duration
//
// Examples:
//
//	Time.Since ( Time.Offset "-1h" ( Time.Now ) ) -> 1h0m0s (approximately)
func (Time) Since(value any) time.Duration {
	return time.Since(convert.ToTime(value))
}

// Until returns the duration until the piped time.
//
// Signatures:
//
//	( value any ) -> time.Duration
//
// Examples:
//
//	Time.Until ( Time.Offset "1h" ( Time.Now ) ) -> 1h0m0s (approximately)
func (Time) Until(value any) time.Duration {
	return time.Until(convert.ToTime(value))
}

// Layout returns the Go reference layout behind a name from
// [TimeLayouts].
//
// Unknown names are an error.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Time.Layout "date" -> 2006-01-02
//	Time.Layout "rfc3339" -> 2006-01-02T15:04:05Z07:00
func (Time) Layout(value any) (string, error) {
	k := normalizeString(value)

	layout, ok := TimeLayouts[k]
	if !ok {
		return "", fmt.Errorf("invalid layout %#q, supported: %s", k, joinStrings(maps.Keys(TimeLayouts)))
	}

	return layout, nil
}

// Is exposes the predicate methods of the Time namespace as a map,
// so they can be passed as predicates.
//
// Examples:
//
//	List "not a time" ( Time.Parse "date" "2025-06-01" ) | List.Filter Time.Is.Zero -> [not a time]
//	List ( Time.Parse "date" "2025-05-01" ) ( Time.Parse "date" "2025-06-01" ) | List.Filter Time.Is.Before ( Time.Parse "date" "2025-06-01" ) -> [2025-05-01 00:00:00 +0000 UTC]
func (ns Time) Is() template.FuncMap {
	return template.FuncMap{
		"Zero":   ns.IsZero,
		"After":  ns.IsAfter,
		"Before": ns.IsBefore,
		"Equal":  ns.IsEqual,
	}
}

func timeCachedLocation(zone any) (*time.Location, error) {
	if z, ok := zone.(*TimeZone); ok && z != nil {
		return locationCache.LoadOrCompute(z.String(), func() (*time.Location, error) {
			return time.FixedZone(z.Name, z.Offset), nil
		})
	}

	loc := strings.TrimSpace(convert.ToString(zone))

	return locationCache.LoadOrCompute(loc, func() (*time.Location, error) {
		return time.LoadLocation(loc)
	})
}
