package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func mustParse(t *testing.T, expr string) *Schedule {
	t.Helper()
	s, err := ParseSchedule(expr)
	if err != nil {
		t.Fatalf("ParseSchedule(%q): %v", expr, err)
	}
	return s
}

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("parse %q: %v", value, err)
	}
	return parsed
}

func setValues(bits []bool) []int {
	var out []int
	for v, set := range bits {
		if set {
			out = append(out, v)
		}
	}
	return out
}

func TestParseFieldForms(t *testing.T) {
	cases := []struct {
		spec string
		want []int
	}{
		{"0,15,30,45", []int{0, 15, 30, 45}},
		{"10-40/10", []int{10, 20, 30, 40}},
		{"*/20", []int{0, 20, 40}},
		{"7", []int{7}},
	}
	for _, tc := range cases {
		bits, err := parseField(tc.spec, minMinute, maxMinute)
		if err != nil {
			t.Fatalf("parseField(%q): %v", tc.spec, err)
		}
		got := setValues(bits)
		if len(got) != len(tc.want) {
			t.Fatalf("%q: got %v, want %v", tc.spec, got, tc.want)
		}
		for i := range tc.want {
			if got[i] != tc.want[i] {
				t.Fatalf("%q: got %v, want %v", tc.spec, got, tc.want)
			}
		}
	}
}

func TestParseScheduleErrors(t *testing.T) {
	for _, expr := range []string{"", "* * * *", "* * * * * *", "60 * * * *", "*/0 * * * *", "a * * * *"} {
		if _, err := ParseSchedule(expr); err == nil {
			t.Fatalf("ParseSchedule(%q) returned no error", expr)
		}
	}
}

func TestNextQuarterHours(t *testing.T) {
	s := mustParse(t, "0,15,30,45 * * * *")
	runs, err := s.NextN(mustTime(t, "2024-03-01T10:07:00Z"), 3)
	if err != nil {
		t.Fatalf("NextN: %v", err)
	}
	want := []string{"2024-03-01T10:15:00Z", "2024-03-01T10:30:00Z", "2024-03-01T10:45:00Z"}
	for i, w := range want {
		if got := runs[i].UTC().Format(time.RFC3339); got != w {
			t.Fatalf("run %d: got %s, want %s", i, got, w)
		}
	}
}

func TestDayOfMonthOrWeekday(t *testing.T) {
	s := mustParse(t, "0 0 1 * 1")
	next, ok := s.Next(mustTime(t, "2024-03-01T00:00:00Z"))
	if !ok {
		t.Fatal("no next run found")
	}
	if got := next.UTC().Format(time.RFC3339); got != "2024-03-04T00:00:00Z" {
		t.Fatalf("got %s, want the first Monday", got)
	}
}

func TestRunReadsStdin(t *testing.T) {
	var out bytes.Buffer
	in := strings.NewReader("# comment\n\n*/30 * * * *\n")
	if err := run([]string{"--count", "2", "--from", "2024-03-01T10:07:00Z"}, in, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines: %v", len(lines), lines)
	}
	if lines[0] != "2024-03-01 10:30 UTC" {
		t.Fatalf("first line = %q", lines[0])
	}
}

func TestRunWithoutExpression(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, strings.NewReader(""), &out); err == nil {
		t.Fatal("expected an error for missing expressions")
	}
}
