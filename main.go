package dayequalsweek

import (
	"time"
)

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

// A returns the number of dates in Gregorian year n for which the day of the
// month equals the ISO 8601 week number of that date.
func A(n int) int {
	c := 0
	for m := range 12 {
		m := time.Month(m + 1)
		for d := range time.Date(n, m+1, 0, 0, 0, 0, 0, time.UTC).Day() {
			d++
			_, w := time.Date(n, m, d, 0, 0, 0, 0, time.UTC).ISOWeek()
			if d == w {
				c++
			}
		}
	}
	return c
}
