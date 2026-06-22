package daymatchesweek

// mod400 returns the mathematical residue of n modulo 400 in the range 0..399.
//
// Transcoding note: Go's % is remainder, not mathematical modulo, so
// -500 % 400 == -100 in Go. The same issue arises in C, C++, C#, and Rust.
// Python differs here: -500 % 400 == 300 already, so a direct port there
// would not need the negative-result correction.
func mod400(n int) int {
	r := n % 400
	if r < 0 {
		r += 400
	}
	return r
}

// Normalize folds any integer year into the canonical range 1..400.
//
// This is valid for the sequence because a(n+400) = a(n).
// In particular, 401 maps to 1, 0 maps to 400, and -1 maps to 399.
//
// Negative years are therefore handled mechanically by the same modulo rule,
// even though the main mathematical presentation of this project is focused
// on positive years.
func Normalize(n int) int {
	return mod400(n-1) + 1
}

// A011763 returns the number of days in Gregorian year n: 365 or 366.
func A011763(n int) int {
	if n%400 == 0 || n%4 == 0 && n%100 != 0 {
		return 366
	}
	return 365
}

// A008685 returns the length of month m in Gregorian year n.
func A008685(n, m int) int {
	return [...]int{31, 28 + (A011763(n) - 365), 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[m-1]
}

func monthOffset(m int) int {
	return [...]int{0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334}[m-1]
}

func isoWeekAt(m, d, jan1Weekday, leapExtra, prevYearWeeks, yearWeeks int) int {
	q := monthOffset(m) + d
	if m > 2 {
		q += leapExtra
	}
	r := 1 + (jan1Weekday+q-2)%7
	w := (q - r + 10) / 7
	if w < 1 {
		return prevYearWeeks
	}
	if w > yearWeeks {
		return 1
	}
	return w
}

// A116369 returns the ISO weekday of January 1 in Gregorian year n,
// with Monday=1, ..., Sunday=7.
func A116369(n int) int {
	return 1 + (7+365*(n-1)+(n-1)/4-(n-1)/100+(n-1)/400)%7
}

// A249404 returns the number of ISO 8601 weeks in Gregorian year n: 52 or 53.
func A249404(n int) int {
	if A116369(n) == 4 || A116369(n) == 3 && A011763(n) == 366 {
		return 53
	}
	return 52
}

// Count returns the number of dates in Gregorian year n for which the day of
// the month matches the ISO 8601 week number of that date.
func Count(year int) int {
	jan1Weekday := A116369(year)
	leapExtra := A011763(year) - 365
	prevYearWeeks := A249404(year - 1)
	yearWeeks := A249404(year)

	n := 0
	for d := 1; d <= 31; d++ {
		for m := 1; m <= 12; m++ {
			if d > A008685(year, m) {
				continue
			}
			if d == isoWeekAt(m, d, jan1Weekday, leapExtra, prevYearWeeks, yearWeeks) {
				n++
			}
		}
	}
	return n
}
