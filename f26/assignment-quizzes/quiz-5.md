---
quiz: 5
---

1. (50 points) 50 points minimum. (You don't need to do anything for this question.)

2. (25 points) Write a Go program that prints the error budget for a composite SLO. It takes two command-line arguments: the total number of minutes in the window and the target percentage of good minutes. It prints the number of bad minutes allowed, which is the total minutes times the fraction of minutes that may be bad, rounded down to a whole number.
Write the whole program: the package, the imports, and `main`.

   Example: (The normal text is what the user types, the *italics* is what the program outputs.)

   ```io
   go run budget.go 40320 99.9
   _40 bad minutes allowed_
   go run budget.go 1000 99
   _10 bad minutes allowed_
   ```

\newpage

3. (25 points) The function below is supposed to report whether a minute is good: every endpoint in `rules` must be present in `metrics` with at least one request, have an availability (good requests divided by total requests) of at least `MinAvailability`, and have a P95 latency no greater than `MaxP95LatencyMs`. `EndpointMetrics` has the `int` fields `TotalRequests` and `GoodRequests` and the `float64` field `P95LatencyMs`; `EndpointThreshold` has the `float64` fields `MinAvailability` and `MaxP95LatencyMs`. The function has four bugs. Fix them by editing the lines that are wrong and writing any new lines in the blank space.

   ```go
   func IsGoodMinute(metrics map[string]EndpointMetrics,
       rules map[string]EndpointThreshold) bool {
       for endpoint, rule := range rules {
           m := metrics[endpoint]



           availability := m.GoodRequests / m.TotalRequests
           if availability < rule.MinAvailability ||
               m.P95LatencyMs >= rule.MaxP95LatencyMs {
               return true
           }
       }
       return false
   }
   ```
