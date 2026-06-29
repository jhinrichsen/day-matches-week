# day-matches-week

This project studies a simple calendar pattern:

> In a given year, how many dates have a day number that matches their week number?

For example, Jun **26** 2026 is in week **26**, so this is a match.
Contrary, Jun **27** is _not_ in week **26**, no match.

That is all this sequence does: it counts those coincidences.

For the year `2026`, the complete list is:

```text
January 1   = week 1
February 6  = week 6
March 11    = week 11
April 16    = week 16
May 21      = week 21
June 26     = week 26
July 31     = week 31
```

Therefore `f(2026) = 7`.

So the project starts from an easy question:

- Which dates in a year have matching numbers?
- How often does that happen?
- Does the pattern repeat?

Only after that do the weekday formulas and periodicity show up.

In formal terms, the sequence is:

> Number of days in Gregorian year `n` for which the day of the month matches the ISO 8601 week number of that date.

## Calendar Convention

Years are interpreted in the proleptic Gregorian calendar:

- Gregorian leap-year rules are used for all positive years.
- This includes years before the historical Gregorian reform of 1582.
- ISO 8601 week numbering is used throughout.

So year `1` means year `1 CE`, treated as if Gregorian rules had already been in force.

## First Observations

Even before writing formulas, a few things stand out:

- matches are rare but not extremely rare
- they tend to occur early in the year
- the largest possible matching day is `31`, so only ISO weeks `1` through `31` can contribute
- the result depends on how weekdays and leap years line up inside the year

That makes the problem concrete enough for a casual reader, but still structured enough to lead to exact mathematics.

## Two Approaches

There are two natural ways to compute `f(n)`.

### 1. Sequential Scan

The direct approach is to iterate over every day of year `n` and count the dates for which

```text
day_of_month(date) = iso_week_number(date)
```

This is simple and easy to verify. The current Go implementation in [main.go](/home/jot/repos/OEIS/main.go) follows this approach using Go's standard library.

Pseudo-code:

```text
count := 0
for each month m in year n:
    for each valid day d in month m:
        if d == ISOWeek(n, m, d):
            count++
return count
```

Advantages:

- straightforward
- easy to reproduce locally
- good as a reference implementation

### 2. Direct Formula

The faster and more OEIS-style approach is to avoid date objects and compute everything arithmetically.

Let

- `L(n) = 1` if `n` is a leap year, else `0`
- `b_m` be the number of days before month `m` in a common year
- `q = b_m + d + [m > 2] * L(n)`

Then:

1. The ISO weekday of Jan. 1 of year `n` is

```text
J(n) = 1 + ((365*(n-1) + floor((n-1)/4) - floor((n-1)/100) + floor((n-1)/400)) mod 7)
```

with Monday = 1, ..., Sunday = 7.

2. The number of ISO weeks in year `n` is

```text
H(n) = 53  if J(n) = 4, or if J(n) = 3 and L(n) = 1
     = 52  otherwise
```

3. For date `(n, m, d)`, its ISO weekday is

```text
r = 1 + (J(n) + q - 2) mod 7
```

4. Its provisional ISO week number is

```text
w0 = floor((q - r + 10)/7)
```

5. The final ISO week number is

```text
W(n, m, d) = H(n-1)  if w0 < 1
           = 1       if w0 > H(n)
           = w0      otherwise
```

Therefore

```text
f(n) = Sum over all valid dates (n, m, d) of [d = W(n, m, d)]
```

This is the method encoded in the `%F` and `%o` lines of [oeis.txt](/home/jot/repos/OEIS/oeis.txt).

Advantages:

- no date library needed
- closer to a proof than to a simulation
- makes periodicity transparent

## Overlapping Cycles

The sequence is shaped by several calendar rhythms acting at the same time.

- The 7-day week controls how weekdays move through the calendar.
- The ordinary 4-year leap-year rhythm shifts later years against earlier ones.
- Together, these two effects create the familiar near-repeat after 28 years.
- The Gregorian century rule interrupts that near-repeat at years such as `100`, `200`, and `300`.
- Only after the full 400-year Gregorian cycle do all of these effects line up again.

So the sequence can be read as an interference pattern:

- a short weekly rhythm
- modulated by the leap-year cycle
- with a larger correction imposed by the century rule

That is why the values look regular for long stretches, then slip, then settle back into a larger exact cycle.

## Periodicity

The sequence is purely periodic with minimal period `400`.

This comes from the Gregorian calendar itself:

- the leap-year pattern repeats every `400` years
- `400` Gregorian years contain exactly `146097` days
- `146097` is divisible by `7`

So after `400` years, both the leap-year structure and the weekday structure return to the same position.

There is also a tempting but incomplete near-period of `28` years:

- a normal 4-year leap cycle shifts weekdays by `1 + 1 + 1 + 2 = 5 (mod 7)`
- after `28 = 7 * 4` years, this often brings the calendar back into near-alignment
- this works for long stretches of years

But it fails at Gregorian century years that are not divisible by `400`, because those years skip the leap day that the simple 28-year pattern expects.

For example:

- years `1`, `29`, `57`, and `85` all have value `9`
- but year `97` has value `8`, so the 28-year pattern has already broken

In one full 400-year period:

- `6` occurs `101` times
- `7` occurs `128` times
- `8` occurs `70` times
- `9` occurs `101` times

Implementation note:

- because `f(n + 400) = f(n)`, code may normalize the input year into the range `1..400` before evaluation
- in this repository, that step is optional and exposed separately as `Normalize(n)`
- the Go package also exposes several OEIS-style helper functions used by `Count(n)`, including `A011763(n)`, `A008685(n, m)`, `A116369(n)`, and `A249404(n)`

Negative-year note:

- the mathematical presentation in this repository is about positive years
- a normalization step such as `1 + ((n - 1) mod 400)` also maps negative integers into `1..400`
- for example, `-1` maps to `399`
- this is available as a separate helper, but negative years are not part of the main mathematical scope described here

## Related OEIS Sequences

This sequence lives in a well-populated calendar corner of the OEIS, but it does not duplicate the most obvious nearby entries.

- [A116369](https://oeis.org/A116369): day of the week of January 1 in a given Gregorian year. This is close in spirit because the weekday anchor of the year is one of the main inputs to the present sequence, but it records only that anchor day, not the day-matches-week coincidences within the year.
- [A178054](https://oeis.org/A178054): weekday index for the first day of each month in the Gregorian calendar. This tracks month-start structure rather than ISO week coincidences.
- [A224946](https://oeis.org/A224946): leap years having 53 Mondays and Tuesdays. This belongs to the family of Gregorian year types classified by weekday distribution. It shares the same 400-year calendar mechanics, but asks for a specific weekday pattern.
- [A224938](https://oeis.org/A224938): years in which Friday the 13th occurs in January and October. This is another year-type sequence determined by the internal weekday layout of a Gregorian year.
- [A224942](https://oeis.org/A224942): years with a particular 365-day weekday distribution and corresponding Friday-the-13th pattern. This occupies the same calendar-structure problem space.
- [A224943](https://oeis.org/A224943): years in which Friday the 13th occurs in August. Again related by mechanism, not by definition.
- [A224950](https://oeis.org/A224950): years in which February 29 falls on Monday. This uses the same Gregorian/leap-year framework and singles out another distinguished date pattern.

So these sequences share the same broad ingredients:

- proleptic Gregorian year structure
- weekday arithmetic
- leap-year effects
- exact 400-year periodicity

But none of them is identical to the present sequence, because none of them counts dates in year `n` for which the day of the month matches the ISO week number of that date.

## Gauß, once again, and as always

The underlying weekday arithmetic goes back to Carl Friedrich Gauß.

That is part of the charm of this sequence: the question itself is about a very concrete modern calendar coincidence, but the arithmetic underneath it comes from the classical problem of determining weekdays. Once the weekday structure of a Gregorian year is understood in the Gauß spirit, the present sequence becomes a question about where ISO week numbering and day-of-month numbering happen to coincide.

## OEIS Notes

The project was briefly proposed to the OEIS, but the submission was rejected as too obscure for the database.

The rejection is fair. This sequence is reproducible, periodic, and mathematically clean enough to analyze, but it does not appear to have the broader mathematical weight or likely search interest that OEIS entries usually need. It is better understood here as a compact calendar-programming problem with some pleasant arithmetic structure than as a central combinatorial object.

That still made the exercise useful:

- it forced the sequence definition into a precise and testable form
- it led to a direct arithmetic formulation instead of a library-based simulation
- it clarified which nearby OEIS calendar sequences are genuinely related and which are only superficially similar

So the OEIS attempt was productive even though the entry itself did not survive review.

## Local Reproduction

Run the sequential Go program:

```bash
go run ./cmd/day-matches-week
```

At the moment [cmd/day-matches-week/main.go](/home/jot/repos/day-matches-week/cmd/day-matches-week/main.go) prints `Count(2026)`.

## Performance

The first two benchmark baselines are stored in [benchmarks/baseline-0.txt](/home/jot/repos/day-matches-week/benchmarks/baseline-0.txt) and [benchmarks/baseline-1.txt](/home/jot/repos/day-matches-week/benchmarks/baseline-1.txt).

A `benchstat` comparison shows that baseline `#1` is materially faster than baseline `#0`.

The difference is not a change from "slow code" to "fast code" in any absolute sense. Both versions are arithmetic and allocation-free. The change is structural:

- baseline `#0` used the more direct nested-loop style: for each month, loop over all valid days in that month
- baseline `#1` uses a more functional counting style: for each candidate day `1..31`, count the months in which that day exists and matches the computed ISO week number

So this benchmark compares two equivalent arithmetic formulations of the same count:

- month/day nested loops
- day-first functional counting

- `Count2026`: `6.108 us/op` -> `2.765 us/op`
- `CountNormalized2026`: `5.776 us/op` -> `2.178 us/op`
- geometric mean improvement: about `58.7%`
- allocations remain at `0 B/op` and `0 allocs/op`

## References

[1] Berndt E. Schwerdtfeger, *Gauß Kalender Formel für Wochentage*, v1.4, March 4, 2015. Local copy: [doc/cald.pdf](/home/jot/repos/day-matches-week/doc/cald.pdf). A newer public copy appears as *Gauss' Calendar Formula for the Day of the Week*, v1.4a, November 14, 2018: https://berndt-schwerdtfeger.de/wp-content/uploads/pdf/cal.pdf

[2] Wikipedia, *Determination of the day of the week*. https://en.wikipedia.org/wiki/Determination_of_the_day_of_the_week

[3] Wikipedia, *ISO week date*. https://en.wikipedia.org/wiki/ISO_week_date

[4] Wikipedia, *Proleptic Gregorian calendar*. https://en.wikipedia.org/wiki/Proleptic_Gregorian_calendar

[5] OEIS A011763, *Number of days in Gregorian year n*. https://oeis.org/A011763

[6] OEIS A008685, *Lengths of months in the Gregorian calendar*. https://oeis.org/A008685

[7] OEIS A116369, *Day of the week corresponding to Jan 01 of a given year*. https://oeis.org/A116369

[8] OEIS A249404, *Number of ISO 8601 weeks associated with the Gregorian year n*. https://oeis.org/A249404

[9] OEIS A178054, *Numbers representing the index of the day of week for the first day of the month in the Gregorian calendar*. https://oeis.org/A178054

[10] OEIS A224946, *Leap years having 53 Mondays and Tuesdays*. https://oeis.org/A224946

[11] OEIS A224938, *Years in which Friday the 13th occurs in January and October*. https://oeis.org/A224938

[12] OEIS A224942, *Years with a particular 365-day weekday distribution and corresponding Friday-the-13th pattern*. https://oeis.org/A224942

[13] OEIS A224943, *Years in which Friday the 13th occurs in August*. https://oeis.org/A224943

[14] OEIS A224950, *Years in which February 29 falls on Monday*. https://oeis.org/A224950

[15] OEIS, internal draft for this sequence: [oeis.txt](/home/jot/repos/day-matches-week/oeis.txt)
