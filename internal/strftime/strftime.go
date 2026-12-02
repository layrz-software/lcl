package strftime

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Format formats t like Python's time.strftime / datetime.strftime in the
// C locale. It supports the common directives (%Y %m %d %H %M %S %f %z %Z %a
// %A %b %B %p %I %j %U %W %w %u %V %G %g %y %C %c %x %X %D %F %T %R %e %k %l
// %s %n %t %%) and the glibc "-" flag (%-d). Unknown directives are emitted
// unchanged, as glibc does.
func Format(t time.Time, format string) string {
	var b strings.Builder
	for i := 0; i < len(format); i++ {
		c := format[i]
		if c != '%' || i+1 >= len(format) {
			b.WriteByte(c)
			continue
		}
		i++
		noPad := false
		if format[i] == '-' && i+1 < len(format) {
			noPad = true
			i++
		}
		s, ok := strftimeDirective(t, format[i])
		if !ok {
			b.WriteByte('%')
			if noPad {
				b.WriteByte('-')
			}
			b.WriteByte(format[i])
			continue
		}
		if noPad {
			s = strings.TrimLeft(s, " 0")
			if s == "" {
				s = "0"
			}
		}
		b.WriteString(s)
	}
	return b.String()
}

// strftimeDirective renders a single directive letter for t by trying each
// directive family in turn.
func strftimeDirective(t time.Time, d byte) (string, bool) {
	if s, ok := dateDirective(t, d); ok {
		return s, true
	}
	if s, ok := timeDirective(t, d); ok {
		return s, true
	}
	return compositeDirective(t, d)
}

// dateDirective renders the calendar directives: names, day, month, year and
// week numbers.
func dateDirective(t time.Time, d byte) (string, bool) {
	isoYear, isoWeek := t.ISOWeek()
	wday := int(t.Weekday())
	yday := t.YearDay() - 1
	switch d {
	case 'a':
		return t.Weekday().String()[:3], true
	case 'A':
		return t.Weekday().String(), true
	case 'w':
		return strconv.Itoa(wday), true
	case 'u':
		if wday == 0 {
			return "7", true
		}
		return strconv.Itoa(wday), true
	case 'd':
		return fmt.Sprintf("%02d", t.Day()), true
	case 'e':
		return fmt.Sprintf("%2d", t.Day()), true
	case 'b', 'h':
		return t.Month().String()[:3], true
	case 'B':
		return t.Month().String(), true
	case 'm':
		return fmt.Sprintf("%02d", int(t.Month())), true
	case 'y':
		return fmt.Sprintf("%02d", t.Year()%100), true
	case 'Y':
		return strconv.Itoa(t.Year()), true
	case 'C':
		return fmt.Sprintf("%02d", t.Year()/100), true
	case 'G':
		return strconv.Itoa(isoYear), true
	case 'g':
		return fmt.Sprintf("%02d", isoYear%100), true
	case 'V':
		return fmt.Sprintf("%02d", isoWeek), true
	case 'j':
		return fmt.Sprintf("%03d", yday+1), true
	case 'U':
		return fmt.Sprintf("%02d", (yday+7-wday)/7), true
	case 'W':
		return fmt.Sprintf("%02d", (yday+7-(wday+6)%7)/7), true
	}
	return "", false
}

// timeDirective renders the clock directives: hours, minutes, seconds, the
// AM/PM marker, zone and epoch seconds.
func timeDirective(t time.Time, d byte) (string, bool) {
	hour12 := t.Hour() % 12
	if hour12 == 0 {
		hour12 = 12
	}
	switch d {
	case 'H':
		return fmt.Sprintf("%02d", t.Hour()), true
	case 'k':
		return fmt.Sprintf("%2d", t.Hour()), true
	case 'I':
		return fmt.Sprintf("%02d", hour12), true
	case 'l':
		return fmt.Sprintf("%2d", hour12), true
	case 'p':
		if t.Hour() < 12 {
			return "AM", true
		}
		return "PM", true
	case 'M':
		return fmt.Sprintf("%02d", t.Minute()), true
	case 'S':
		return fmt.Sprintf("%02d", t.Second()), true
	case 'f':
		return fmt.Sprintf("%06d", t.Nanosecond()/1000), true
	case 'z':
		return t.Format("-0700"), true
	case 'Z':
		return t.Format("MST"), true
	case 's':
		return strconv.FormatInt(t.Unix(), 10), true
	}
	return "", false
}

// compositeDirective renders the directives that expand to several fields or
// to literal characters.
func compositeDirective(t time.Time, d byte) (string, bool) {
	switch d {
	case 'c':
		return fmt.Sprintf("%s %s %2d %02d:%02d:%02d %d", t.Weekday().String()[:3],
			t.Month().String()[:3], t.Day(), t.Hour(), t.Minute(), t.Second(), t.Year()), true
	case 'x', 'D':
		return fmt.Sprintf("%02d/%02d/%02d", int(t.Month()), t.Day(), t.Year()%100), true
	case 'X', 'T':
		return fmt.Sprintf("%02d:%02d:%02d", t.Hour(), t.Minute(), t.Second()), true
	case 'F':
		return fmt.Sprintf("%d-%02d-%02d", t.Year(), int(t.Month()), t.Day()), true
	case 'R':
		return fmt.Sprintf("%02d:%02d", t.Hour(), t.Minute()), true
	case 'n':
		return "\n", true
	case 't':
		return "\t", true
	case '%':
		return "%", true
	}
	return "", false
}
