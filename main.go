package main

import (
	"fmt"
	"time"
)

func a(n int) int {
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

func main() { fmt.Println(a(2026)) }
