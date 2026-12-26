package humanize

import (
	"fmt"
	"time"
)

const (
	timeUnitSecond = "second"
	timeUnitMinute = "minute"
	timeUnitHour   = "hour"
	timeUnitDay    = "day"
	timeUnitWeek   = "week"
	timeUnitMonth  = "month"
	timeUnitYear   = "year"
)

// TimeElapsedParts returns the elapsed time as an integer value and its corresponding time unit.
func TimeElapsedParts(from, to time.Time) (int, string) {
	var (
		timeUnit     string
		timeInterval int
	)

	if from.After(to) {
		to = from
	}

	diff := to.Sub(from)

	switch {
	case diff < time.Minute:
		timeInterval = int(diff / time.Second)
		timeUnit = timeUnitSecond
	case diff < time.Hour:
		timeInterval = int(diff / time.Minute)
		timeUnit = timeUnitMinute
	case diff < 24*time.Hour:
		timeInterval = int(diff / time.Hour)
		timeUnit = timeUnitHour
	case diff < 7*24*time.Hour:
		timeInterval = int(diff / (24 * time.Hour))
		timeUnit = timeUnitDay
	case from.AddDate(0, 1, 0).After(to):
		timeInterval = int(diff / (7 * 24 * time.Hour))
		timeUnit = timeUnitWeek
	case from.AddDate(1, 0, 0).After(to):
		months := 0
		tmp := from
		for tmp.AddDate(0, 1, 0).Before(to) || tmp.AddDate(0, 1, 0).Equal(to) {
			tmp = tmp.AddDate(0, 1, 0)
			months++
		}
		timeInterval = months
		timeUnit = timeUnitMonth
	default:
		years := 0
		tmp := from
		for tmp.AddDate(1, 0, 0).Before(to) || tmp.AddDate(1, 0, 0).Equal(to) {
			tmp = tmp.AddDate(1, 0, 0)
			years++
		}
		timeInterval = years
		timeUnit = timeUnitYear
	}

	if timeInterval > 1 {
		timeUnit += "s"
	}

	return timeInterval, timeUnit
}

// TimeSinceWithNow returns the time elapsed since the given timestamp using the specified current time and suffix.
// If less than one unit has elapsed, it returns "less 1 unit" followed by the suffix.
func TimeElapsed(from, to time.Time) string {
	timeInterval, timeUnit := TimeElapsedParts(from, to)

	return fmt.Sprintf("%d %s", timeInterval, timeUnit)
}

// TimeSinceWithNow returns the time elapsed since the given timestamp using the specified current time and suffix.
func TimeSinceWithNow(t time.Time, now time.Time, suffix string) string {
	timeInterval, timeUnit := TimeElapsedParts(t, now)

	var prefix string

	if timeInterval <= 0 {
		timeInterval = 1
		prefix = "less "
	}

	return fmt.Sprintf("%s%d %s%s", prefix, timeInterval, timeUnit, suffix)
}

// TimeSince returns the time elapsed since the given timestamp with the specified suffix.
// If less than one unit has elapsed, it returns "less 1 unit" followed by the suffix.
func TimeSince(t time.Time, suffix string) string {
	return TimeSinceWithNow(t, time.Now(), suffix)
}

// TimeAgoWithNow returns the time elapsed since the given timestamp relative to the specified current time.
func TimeAgoWithNow(t time.Time, now time.Time) string {
	return TimeSinceWithNow(t, now, " ago")
}

// TimeAgo returns the time elapsed since the given timestamp with the suffix " ago".
func TimeAgo(t time.Time) string {
	return TimeSince(t, " ago")
}
