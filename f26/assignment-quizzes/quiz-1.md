---
quiz: 1
---

1. (50 points) 50 points minimum. (You don't need to do anything for this question.)

2. (25 points) Write "Hello World" in Go. It should be the full program with all necessary parts that can run with:

   Example: (The normal text is what the user types, the *italics* is what the program outputs.)

   ```io
   go run hello.go
   _Hello World_
   ```

\newpage

3. (25 points) Implement the function below. It prints how much of a TPU is being used and how many watts the TPU is drawing. Call `tpuUtilFunc` with `gb` to get the utilization: a number between 0 and 1 (0 not used, 1 fully used). A TPU that is fully used draws 350 watts, and the watts drawn scale with the utilization. Print the gigabytes, the percentage, and the watts as whole numbers (no decimal places), and then return.
   If the memory is less than or equal to 0, print `No memory`.

   Example: (The *italics* is what the function prints.) If the utilization is 0.5 at 32G, then `PrintUtilization(32, tpuUtilFunc)` prints:

   ```io
   _At 32G the TPU is 50% used drawing 175 watts_
   ```

   Example: (The *italics* is what the function prints.) If gb is -1, then `PrintUtilization(-1, tpuUtilFunc)` prints:

   ```io
   _No memory_
   ```

   ```go
   func PrintUtilization(gb float64, tpuUtilFunc func(gb float64) float64) {
   ```
