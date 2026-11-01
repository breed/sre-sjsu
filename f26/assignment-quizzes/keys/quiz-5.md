# CMPE 189 Quiz 5 key

Q1 (50 points): minimum grade, no response needed.

## Q2 (25 points) write a program: the error budget in bad minutes

```go
package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	total, _ := strconv.Atoi(os.Args[1])
	target, _ := strconv.ParseFloat(os.Args[2], 64)
	allowed := int(math.Floor(float64(total) * (1 - target/100)))
	fmt.Printf("%d bad minutes allowed\n", allowed)
}
```

`int(x)` truncates toward zero, which is the same as `math.Floor` for a non-negative value, so `allowed := int(float64(total) * (1 - target/100))` without the `math` import is also full credit. `strconv.ParseFloat` for both arguments, or `fmt.Sscanf`, is fine too.

full credit needs:

- `package main`, imports for `fmt`, `os`, and `strconv` (plus `math` if `math.Floor` is used), and `func main()`
- the two arguments taken from `os.Args[1]` and `os.Args[2]` and converted with `strconv.Atoi` / `strconv.ParseFloat` (or `fmt.Sscanf`)
- the bad fraction computed from the percentage: `1 - target/100` (or `(100 - target) / 100`)
- the product rounded down to a whole number: `math.Floor` or an `int(...)` conversion of the product
- printing the sentence `40 bad minutes allowed`

variable names are the student's choice, and ignoring the errors from the conversions is fine. small slips in the quotes or a missing `\n` cost nothing.

minimal credit 8 points:

- has a main function
- has an import section with some of the correct imports
- has a mostly correct print statement

points above minimal (must get minimal credit):

- a missing import, or an unused import: -3
- the percentage not divided by 100 (`1 - target` with `target` 99.9): -8
- the fraction the wrong way around (`total * target/100`, which prints the good minutes): -8
- the product printed as a float (`40.32 bad minutes allowed`) or rounded with `math.Round`/`math.Ceil` instead of down: -5
- `os.Args[0]` and `os.Args[1]` used for the two numbers (off by one): -5
- the arguments used as strings without conversion (`os.Args[1] * ...`), or read from stdin instead of the command line: -8
- the numbers hard-coded instead of taken from the arguments: -17

## Q3 (25 points) fix the bug: IsGoodMinute

```go
func IsGoodMinute(metrics map[string]EndpointMetrics, rules map[string]EndpointThreshold) bool {
	for endpoint, rule := range rules {
		m, ok := metrics[endpoint]
		if !ok || m.TotalRequests == 0 {
			return false
		}
		availability := float64(m.GoodRequests) / float64(m.TotalRequests)
		if availability < rule.MinAvailability ||
		    m.P95LatencyMs > rule.MaxP95LatencyMs {
			return false
		}
	}
	return true
}
```

the four bugs, each with its fix and the deduction for leaving it unfixed:

1. a missing endpoint or one with no requests is not caught, and `m.TotalRequests == 0` divides by zero: add `, ok` to the lookup and `if !ok || m.TotalRequests == 0 { return false }` (checking only `m.TotalRequests == 0` is fine, since a missing key gives the zero value): -8
2. `m.GoodRequests / m.TotalRequests` is integer division, so availability is 1 only when every request succeeded and 0 otherwise: convert both sides with `float64(...)` (converting just one side is fine): -17
3. the return values are swapped: a failing endpoint must `return false` and the loop falling through must `return true`: -17
4. `>=` on the latency check fails a minute whose P95 is exactly the threshold: change to `>`: -3

full credit needs all four fixed. the fixes to the two returns count as one bug: swapping only one of them leaves the function returning `true` on every path (or `false` on every path), which is the same -17.

deductions:

- the zero-request check added but it returns `true` (treating a missing endpoint as healthy): -5
- the zero-request check placed after the division, so the panic still happens: -5
- the availability converted with `float64(m.GoodRequests / m.TotalRequests)` (the division is still integer division inside the conversion): -17
- a fix that breaks something else (for example changing `<` to `<=` on the availability check, so an endpoint exactly at its target fails): -3
- the loop rewritten to iterate over `metrics` instead of `rules`, so an endpoint missing from `metrics` is never checked: -8
