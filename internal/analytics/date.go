package analytics

import (
	"fmt"
	"time"
)

// Date is a calendar date without a zone: a workout's local date or the as-of date.
type Date struct {
	days int // since 1970-01-01
}

// LocalDate is the calendar date of an instant in an IANA time zone.
func LocalDate(ms int64, zone string) (Date, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return Date{}, fmt.Errorf("analytics: time zone %q: %w", zone, err)
	}
	return dateIn(ms, loc), nil
}

func dateIn(ms int64, loc *time.Location) Date {
	y, m, d := time.UnixMilli(ms).In(loc).Date()
	return Date{days: int(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400)}
}

func (d Date) time() time.Time { return time.Unix(int64(d.days)*86400, 0).UTC() }

// String is the date as YYYY-MM-DD.
func (d Date) String() string { return d.time().Format(time.DateOnly) }

// Sub is the number of calendar days from e to d.
func (d Date) Sub(e Date) int { return d.days - e.days }

// AddDays is the date n days later.
func (d Date) AddDays(n int) Date { return Date{days: d.days + n} }

// Monday is the first day of d's ISO week.
func (d Date) Monday() Date { return d.AddDays(-((int(d.time().Weekday()) + 6) % 7)) }

// ISOWeek names d's ISO week, as 2026-W07.
func (d Date) ISOWeek() string {
	y, w := d.time().ISOWeek()
	return fmt.Sprintf("%d-W%02d", y, w)
}
