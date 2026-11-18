# CMPE 189 Quiz 5 key

Q1 (50 points): minimum grade, no response needed.

this quiz has only two questions, so Q2 is worth 50 points and its deductions are double the usual rubric levels (-6 minor, -16 partial, -34 severe).

## Q2 (50 points) write a function: the error budget in bad minutes

```go
func AllowedBadMinutes(totalMinutes int, targetPercent float64) int {
	badFraction := 1 - targetPercent/100
	return int(math.Floor(float64(totalMinutes) * badFraction))
}
```

`int(x)` truncates toward zero, which is the same as `math.Floor` for a non-negative value, so `return int(float64(totalMinutes) * (1 - targetPercent/100))` is also full credit. `(100 - targetPercent) / 100` for the bad fraction is fine too, and so is doing it all in one expression.

full credit needs:

- the signature: `func AllowedBadMinutes`, an `int` parameter and a `float64` parameter in that order, and an `int` return type
- the bad fraction computed from the percentage: `1 - targetPercent/100` (or `(100 - targetPercent) / 100`)
- the total converted with `float64(...)` so it can be multiplied by the fraction
- the product rounded down to a whole number and converted to `int`: `int(...)`, with or without `math.Floor`
- the result returned with `return`

parameter names are the student's choice. the package, imports, and `main` were not asked for: writing them costs nothing, and neither does leaving out the `math` import when `math.Floor` is used.

minimal credit 16 points:

- has a `func` with a name and a parameter list
- has a `return` statement
- has some arithmetic on the two parameters

points above minimal (must get minimal credit):

- a missing or wrong return type, or a parameter with the wrong type (for example both `int`, or the total as `float64`): -6
- the total multiplied by the fraction without a `float64(...)` conversion (`totalMinutes * (1 - targetPercent/100)`, which does not compile): -6
- the result not converted to `int` (returning the `float64` product from a function declared to return `int`): -6
- the percentage not divided by 100 (`1 - targetPercent` with `targetPercent` 99.9): -16
- the fraction the wrong way around (`totalMinutes * targetPercent/100`, which gives the good minutes): -16
- rounded with `math.Round` or `math.Ceil` instead of down: -10
- the result printed instead of returned: -16
- the values read from `os.Args` or stdin instead of the parameters: -16
- the numbers hard-coded instead of taken from the parameters: -34
