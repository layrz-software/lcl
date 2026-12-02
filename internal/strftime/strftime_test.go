package strftime

import (
	"testing"
	"time"
)

// panama is a fixed -05:00 zone without DST for offset and name checks.
var panama = time.FixedZone("EST", -5*3600)

func TestFormatDirectives(t *testing.T) {
	// Tuesday 2023-11-14 22:13:20.123456 UTC: ISO week 46, day of year 318.
	tm := time.Date(2023, 11, 14, 22, 13, 20, 123456000, time.UTC)
	cases := []struct{ format, want string }{
		{"%a", "Tue"}, {"%A", "Tuesday"}, {"%w", "2"}, {"%u", "2"},
		{"%d", "14"}, {"%e", "14"}, {"%b", "Nov"}, {"%h", "Nov"}, {"%B", "November"},
		{"%m", "11"}, {"%y", "23"}, {"%Y", "2023"}, {"%C", "20"},
		{"%G", "2023"}, {"%g", "23"}, {"%V", "46"}, {"%j", "318"}, {"%U", "46"}, {"%W", "46"},
		{"%H", "22"}, {"%k", "22"}, {"%I", "10"}, {"%l", "10"}, {"%p", "PM"},
		{"%M", "13"}, {"%S", "20"}, {"%f", "123456"}, {"%z", "+0000"}, {"%Z", "UTC"},
		{"%s", "1700000000"},
		{"%c", "Tue Nov 14 22:13:20 2023"},
		{"%x", "11/14/23"}, {"%D", "11/14/23"},
		{"%X", "22:13:20"}, {"%T", "22:13:20"},
		{"%F", "2023-11-14"}, {"%R", "22:13"},
		{"%n", "\n"}, {"%t", "\t"}, {"%%", "%"},
		{"%Y-%m-%d %H:%M:%S", "2023-11-14 22:13:20"},
		{"plain text", "plain text"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := Format(tm, tc.format); got != tc.want {
			t.Errorf("Format(%q) = %q, want %q", tc.format, got, tc.want)
		}
	}
}

func TestFormatBoundaries(t *testing.T) {
	sunday := time.Date(2023, 11, 5, 0, 5, 0, 0, time.UTC)
	cases := []struct{ format, want string }{
		{"%u %w", "7 0"},         // Sunday is 7 in ISO numbering and 0 in C
		{"%I %l %p", "12 12 AM"}, // midnight reads as 12 AM
		{"%e|%k", " 5| 0"},       // space padded fields
		{"%-d|%-m|%-H|%-M", "5|11|0|5"},
		{"%-S", "0"}, // an all-zero field collapses to a single 0
		{"%U %W", "45 44"},
		{"%Q", "%Q"},   // unknown directives pass through unchanged
		{"%-Q", "%-Q"}, // including with the no-padding flag
		{"100%", "100%"},
		{"%-", "%-"},
	}
	for _, tc := range cases {
		if got := Format(sunday, tc.format); got != tc.want {
			t.Errorf("Format(%q) = %q, want %q", tc.format, got, tc.want)
		}
	}
}

func TestFormatZoneAndYearEdges(t *testing.T) {
	tm := time.Date(2024, 1, 1, 13, 0, 0, 0, panama)
	if got := Format(tm, "%z %Z %I%p"); got != "-0500 EST 01PM" {
		t.Errorf("zone formatting = %q", got)
	}
	// 2021-01-03 belongs to ISO week 53 of 2020.
	edge := time.Date(2021, 1, 3, 12, 0, 0, 0, time.UTC)
	if got := Format(edge, "%G-W%V %g"); got != "2020-W53 20" {
		t.Errorf("ISO year edge = %q", got)
	}
}
