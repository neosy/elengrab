package humanize

import (
	"testing"
	"time"
)

func TestTimeElapsedParts(t *testing.T) {
	from := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		to           time.Time
		wantInterval int
		wantUnit     string
	}{
		{
			name:         "Zero",
			to:           from,
			wantInterval: 0,
			wantUnit:     timeUnitSecond,
		},
		{
			name:         "Less than second",
			to:           from.Add(500 * time.Millisecond),
			wantInterval: 0,
			wantUnit:     timeUnitSecond,
		},
		{
			name:         "Seconds",
			to:           from.Add(45 * time.Second),
			wantInterval: 45,
			wantUnit:     timeUnitSecond + "s",
		},
		{
			name:         "Minute",
			to:           from.Add(time.Minute),
			wantInterval: 1,
			wantUnit:     timeUnitMinute,
		},
		{
			name:         "Minutes",
			to:           from.Add(15 * time.Minute),
			wantInterval: 15,
			wantUnit:     timeUnitMinute + "s",
		},
		{
			name:         "Hour",
			to:           from.Add(time.Hour),
			wantInterval: 1,
			wantUnit:     timeUnitHour,
		},
		{
			name:         "Hours",
			to:           from.Add(5 * time.Hour),
			wantInterval: 5,
			wantUnit:     timeUnitHour + "s",
		},
		{
			name:         "Day",
			to:           from.Add(24 * time.Hour),
			wantInterval: 1,
			wantUnit:     timeUnitDay,
		},
		{
			name:         "Days",
			to:           from.Add(3 * 24 * time.Hour),
			wantInterval: 3,
			wantUnit:     timeUnitDay + "s",
		},
		{
			name:         "Week",
			to:           from.Add(7 * 24 * time.Hour),
			wantInterval: 1,
			wantUnit:     timeUnitWeek,
		},
		{
			name:         "Weeks",
			to:           from.Add(14 * 24 * time.Hour),
			wantInterval: 2,
			wantUnit:     timeUnitWeek + "s",
		},
		{
			name:         "Month",
			to:           from.AddDate(0, 1, 0),
			wantInterval: 1,
			wantUnit:     timeUnitMonth,
		},
		{
			name:         "Months",
			to:           from.AddDate(0, 6, 0),
			wantInterval: 6,
			wantUnit:     timeUnitMonth + "s",
		},
		{
			name:         "Year",
			to:           from.AddDate(1, 0, 0),
			wantInterval: 1,
			wantUnit:     timeUnitYear,
		},
		{
			name:         "Years",
			to:           from.AddDate(3, 0, 0),
			wantInterval: 3,
			wantUnit:     timeUnitYear + "s",
		},
		{
			name:         "Reverse dates",
			to:           from.Add(-24 * time.Hour),
			wantInterval: 0,
			wantUnit:     timeUnitSecond,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotInterval, gotUnit := TimeElapsedParts(from, test.to)

			if gotInterval != test.wantInterval {
				t.Errorf("TimeElapsedParts() interval = %d, want %d", gotInterval, test.wantInterval)
			}

			if gotUnit != test.wantUnit {
				t.Errorf("TimeElapsedParts() unit = %q, want %q", gotUnit, test.wantUnit)
			}
		})
	}
}
