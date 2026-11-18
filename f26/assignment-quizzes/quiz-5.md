---
quiz: 5
---

1. (50 points) 50 points minimum. (You don't need to do anything for this question.)

2. (50 points) Write a Go function `AllowedBadMinutes` that computes the error budget for a composite SLO. It takes two parameters: the total number of minutes in the window (an `int`) and the target percentage of good minutes (a `float64`). It returns the number of bad minutes allowed (an `int`), which is the total minutes times the fraction of minutes that may be bad, rounded down to a whole number.
Write the whole function, including its signature. You do not need to write the package, the imports, or `main`.

   Example:

   ```go
   AllowedBadMinutes(40320, 99.9) // returns 40
   AllowedBadMinutes(1000, 99)    // returns 10
   ```
