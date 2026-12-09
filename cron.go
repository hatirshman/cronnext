package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Field bounds for the five standard cron positions.
const (
	minMinute = 0
	maxMinute = 59
	minHour   = 0
	maxHour   = 23
	minDOM    = 1
	maxDOM    = 31
	minMonth  = 1
	maxMonth  = 12
	minDOW    = 0
	maxDOW    = 7
)

// searchHorizon caps the minute scan at roughly four years.
const searchHorizon = 4 * 366 * 24 * 60

// Schedule is a parsed cron expression. Every field is a bitmap of allowed
// values, so a match costs one slice lookup per field.
type Schedule struct {
	expr    string
	minute  []bool
	hour    []bool
	dom     []bool
	month   []bool
	dow     []bool
	domStar bool
	dowStar bool
}

// ParseSchedule parses "minute hour day-of-month month day-of-week".
func ParseSchedule(expr string) (*Schedule, error) {
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return nil, fmt.Errorf("expected 5 fields, got %d", len(fields))
	}
	s := &Schedule{
		expr:    strings.Join(fields, " "),
		domStar: fields[2] == "*",
		dowStar: fields[4] == "*",
	}
	var err error
	if s.minute, err = parseField(fields[0], minMinute, maxMinute); err != nil {
		return nil, fmt.Errorf("minute: %w", err)
	}
	if s.hour, err = parseField(fields[1], minHour, maxHour); err != nil {
		return nil, fmt.Errorf("hour: %w", err)
	}
	if s.dom, err = parseField(fields[2], minDOM, maxDOM); err != nil {
		return nil, fmt.Errorf("day of month: %w", err)
	}
	if s.month, err = parseField(fields[3], minMonth, maxMonth); err != nil {
		return nil, fmt.Errorf("month: %w", err)
	}
	if s.dow, err = parseField(fields[4], minDOW, maxDOW); err != nil {
		return nil, fmt.Errorf("day of week: %w", err)
	}
	if s.dow[maxDOW] {
		s.dow[minDOW] = true
	}
	return s, nil
}

// parseField expands one field spec into a bitmap covering lo..hi.
func parseField(spec string, lo, hi int) ([]bool, error) {
	bits := make([]bool, hi+1)
	for _, part := range strings.Split(spec, ",") {
		if part == "" {
			return nil, fmt.Errorf("empty list element")
		}
		base, stepText, hasStep := strings.Cut(part, "/")
		step := 1
		if hasStep {
			n, err := strconv.Atoi(stepText)
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("bad step %q", stepText)
			}
			step = n
		}
		start, end := lo, hi
		switch {
		case base == "*":
			// whole range
		case strings.Contains(base, "-"):
			loText, hiText, _ := strings.Cut(base, "-")
			var err error
			if start, err = strconv.Atoi(loText); err != nil {
				return nil, fmt.Errorf("bad range start %q", loText)
			}
			if end, err = strconv.Atoi(hiText); err != nil {
				return nil, fmt.Errorf("bad range end %q", hiText)
			}
		default:
			n, err := strconv.Atoi(base)
			if err != nil {
				return nil, fmt.Errorf("bad value %q", base)
			}
			start, end = n, n
		}
		if start < lo || end > hi || start > end {
			return nil, fmt.Errorf("%q outside %d-%d", part, lo, hi)
		}
		for v := start; v <= end; v += step {
			bits[v] = true
		}
	}
	return bits, nil
}

// matches reports whether t falls on a minute the schedule fires.
func (s *Schedule) matches(t time.Time) bool {
	if !s.minute[t.Minute()] || !s.hour[t.Hour()] || !s.month[int(t.Month())] {
		return false
	}
	domOK := s.dom[t.Day()]
	dowOK := s.dow[int(t.Weekday())]
	if s.domStar || s.dowStar {
		return domOK && dowOK
	}
	return domOK || dowOK
}

// Next returns the first firing minute strictly after from.
func (s *Schedule) Next(from time.Time) (time.Time, bool) {
	cursor := from.Truncate(time.Minute).Add(time.Minute)
	for i := 0; i < searchHorizon; i++ {
		if s.matches(cursor) {
			return cursor, true
		}
		cursor = cursor.Add(time.Minute)
	}
	return time.Time{}, false
}

// NextN returns up to n firing minutes strictly after from.
func (s *Schedule) NextN(from time.Time, n int) ([]time.Time, error) {
	if n < 0 {
		return nil, fmt.Errorf("count must not be negative")
	}
	runs := make([]time.Time, 0, n)
	cursor := from
	for len(runs) < n {
		next, ok := s.Next(cursor)
		if !ok {
			return runs, fmt.Errorf("no run within %d minutes", searchHorizon)
		}
		runs = append(runs, next)
		cursor = next
	}
	return runs, nil
}

// String returns the normalized expression.
func (s *Schedule) String() string { return s.expr }
