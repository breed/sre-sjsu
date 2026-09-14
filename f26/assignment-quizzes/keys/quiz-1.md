# CMPE 189 Quiz 1 key

Q1 (50 points): minimum grade, no response needed.

## Q2 (25 points) write a program: Hello World in Go

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello World")
}
```

full credit needs:

- `package main`
- imports `fmt`
- a `func main()` that is the entry point
- prints `Hello World` (`fmt.Println`, or `fmt.Print`/`fmt.Printf` with a newline)

deductions:

- missing `package main`, or the package is named something else: -3
- missing the `import "fmt"`: -3
- wrong printed text (case, missing word, extra punctuation): -3
- no `func main()`: statements at file scope, or the printing sits in another function that is never called: -8
- written in another language (C++, Python, ...): -17

## Q3 (25 points) implement function: PrintUtilization

```go
func PrintUtilization(gb float64, tpuUtilFunc func(gb float64) float64) {
	if gb <= 0 {
		fmt.Println("No memory")
		return
	}
	util := tpuUtilFunc(gb)
	watts := util * 350.0
	fmt.Printf("At %.0fG the TPU is %.0f%% used drawing %.0f watts\n", gb, util*100, watts)
}
```

full credit needs:

- prints `No memory` and returns without calling `tpuUtilFunc` when `gb <= 0`
- calls `tpuUtilFunc(gb)` to get the utilization
- turns the utilization into a percentage (`util * 100`)
- computes the watts as `util * 350`
- prints one line of the form `At 32G the TPU is 50% used drawing 175 watts`, all three numbers without decimals

building the line another way (`fmt.Println` on a `fmt.Sprintf`, or `strconv` plus concatenation) is full credit if the printed line matches.

deductions:

- prints decimals (`At 32.000000G ...`, `50.000000%`), values otherwise right: -3
- verb mismatch (`%d` on a `float64`) or a missing `%%` for the percent sign, values otherwise right: -3
- message wording differs (missing `G`, missing `watts`, reordered), values otherwise right: -3
- checks `gb < 0` instead of `gb <= 0`, or prints `No memory` but falls through and also prints the utilization line: -3
- no `No memory` case at all: -8
- percentage scaled by something other than 100, or watts by something other than 350: -8
- uses `gb` or a made-up constant as the utilization instead of calling `tpuUtilFunc`: -8
- returns the values or the string instead of printing: -8
- prints the utilization but never the watts (or the reverse): -8
- no use of the utilization at all: -17
