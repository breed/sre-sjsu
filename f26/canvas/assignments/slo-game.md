title: SLO Game
points: 20
assignment_group: Assignments
submission_types: online_text_entry
published: true

**Topic:** Week 11: Identifying and Setting Service Level Objectives (SLOs)

**Weight:** Take-Home Lab (20 points)

**Due:** Monday, November 16, 2026 at 1:00 PM. Submit your written answers as a text entry in Canvas along with the git commit hash of your submission.

**Questions and issues:** post to [Discussion: SLO Game](https://sjsu.instructure.com/courses/1632479/discussion_topics/5968692)

---

Language: Go

Learning Objectives:

1. Identify Service Level Indicators (SLIs) for multi-tier Critical User Journeys (CUJs)
2. Compose Service Level Objectives (SLOs)
    1. calculate the associated error budget
    2. …

## Scenario: "Game!"

You are the lead SRE for "Game!", a popular online multiplayer game. The product team has defined the primary Critical User Journey (CUJ) for player onboarding and beginning active gameplay as the "App Launch and Session Start CUJ". It requires that three separate RPC endpoints work in sequence:

1. POST /api/createAccount, for initial registration. This is a low-volume endpoint, with ~100 requests per minute. It is mission-critical for new players
2. POST /api/authenticate, for obtaining a session token. This receives ~1k requests per minute
3. POST /api/syncData, for synchronization game state. Player sessions send this request every few seconds during active game play; about 100k requests per minute.

## Background

Last week, a game outage happened when the backing database for account creation failed completely with 100% account-creation errors. However, because /api/syncData handled 100,000 successful requests per minute, the global server-side availability success metric remained at 99.9%, masking the fact that zero new users could register for 6 hours.

## Goal / problem statements

Mathematically analyze this failure and implement a robust SLO evaluation engine in Go that uses time-windowed composite evaluation to ensure no endpoint failure goes undetected.

1. Suppose that, over a ten-minute period, Game! receives the following request volumes across these three endpoints:
    1. /api/createAccount: 1,000 total requests, of which 500 return HTTP 500 Internal Server Error (50% failure rate).
    2. /api/authenticate: 10,000 total requests, of which 100 return HTTP 500 (1% failure rate).
    3. /api/syncData: 1,000,000 total requests, of which 0 return errors (100% success rate).
2. Calculate the global, aggregate request-ratio availability SLI
    1. SLI<sub>global</sub> = GoodRequestsAcrossAllEndpoints / TotalRequestsAcrossAllEndpoints × 100%
    2. Evaluate this performance against the SLO
    3. The service has a target availability SLO of 99.5%: does this aggregate SLI meet that?
        1. How does the global aggregation of request-ratio availability protect or fail to protect the CUJ for new registrations?
3. To address the problem of volume masking ("bad minute", per The Art of SLOs, supplementary reading), build a composite SLO
    1. identify 1-minute endpoint thresholds
        1. /api/createAccount: 1-minute availability 99.0% AND P95 latency 500ms.
        2. /api/authenticate: 1-minute availability 99.0% AND P95 latency 200ms.
        3. /api/syncData: 1-minute availability 99.9% AND P95 latency 100ms.
    2. define "good minute" rules: the boolean condition required for a 1-minute window to be classified as a "Good Minute" (Window<sub>good</sub> = true)
    3. Write out the mathematical formula for the 28-day Composite Window Availability SLI (SLI<sub>composite</sub>) based on GoodMinutes vs TotalMinutes (M<sub>total</sub> = 40,320 minutes)
4. Error Budget Allocation: If the 28-day Composite SLO target is set to 99.9% Good Minutes, calculate the exact Error Budget in terms of allowed "Bad Minutes" over a 28-day rolling window (40,320 total minutes).
    1. Burn Rate Calculation: If an ongoing deployment causes 2 Bad Minutes every hour, how many days will it take to completely exhaust the 28-day Error Budget?
    2. Policy Enforcement: What operational action must SRE enforce when the Error Budget reaches 0 minutes remaining?
5. Implement an automated SLO Evaluation and Policy Enforcement Engine in Go
    1. parse simulated 1-minute request telemetry records, evaluate per-endpoint health, determine window status, compute the rolling Composite SLO, and output release policy status

```go
package main

import (
	"fmt"
	"math"
	"time"
)

// EndpointMetrics holds aggregated 1-minute telemetry for a specific RPC endpoint.
type EndpointMetrics struct {
	Endpoint      string
	TotalRequests int
	GoodRequests  int
	P95LatencyMs  float64
}

// MinuteWindow represents telemetry collected across all endpoints in a 1-minute window.
type MinuteWindow struct {
	WindowID  int
	Timestamp time.Time
	Metrics   map[string]EndpointMetrics // Keyed by endpoint path, e.g. "/api/createAccount"
}

// EndpointThreshold defines the target criteria for a single endpoint.
type EndpointThreshold struct {
	MinAvailability float64 // e.g. 0.99 for 99%
	MaxP95LatencyMs float64 // e.g. 500.0 ms
}

// SLOConfig defines the global SLO targets and thresholds.
type SLOConfig struct {
	TargetCompositeSLO float64                      // e.g. 0.999 for 99.9%
	EndpointRules      map[string]EndpointThreshold // Keyed by endpoint path
}

// WindowEvaluationResult stores the output of evaluating a single 1-minute window.
type WindowEvaluationResult struct {
	WindowID       int
	IsGoodWindow   bool
	FailedEndpoint string // Empty if IsGoodWindow is true; otherwise lists failing endpoint
	FailureReason  string
}

// OperationalStatus represents the policy decision derived from remaining error budget.
type OperationalStatus string

const (
	StatusOK            OperationalStatus = "STATUS_OK: Normal Operations & Releases Allowed"
	StatusWarning       OperationalStatus = "STATUS_WARNING: High Error Budget Burn Rate"
	StatusFreezeDeploys OperationalStatus = "FREEZE_RELEASES: Error Budget Exhausted! Feature Freeze Engaged"
)

// OverallSLOResult holds final composite statistics and policy decision.
type OverallSLOResult struct {
	TotalWindows      int
	GoodWindows       int
	BadWindows        int
	AchievedSLO       float64
	AllowedBadWindows int
	RemainingBudget   int
	PolicyStatus      OperationalStatus
}
```

1. implement the following three core functions in slo_evaluator.go:
    1. EvaluateMinuteWindow(window MinuteWindow, config SLOConfig) WindowEvaluationResult (10 Points)
        1. Iterate over every endpoint defined in config.EndpointRules
        2. If an endpoint is missing from window.Metrics or has TotalRequests == 0, treat it as an omission failure (mark window as Bad)
        3. For each endpoint, compute its 1-minute availability ratio:
            1. Availability = GoodRequests / TotalRequests
            2. Check if Availability < MinAvailability OR P95LatencyMs > MaxP95LatencyMs.
            3. If ANY endpoint fails either condition, return WindowEvaluationResult with IsGoodWindow = false, setting FailedEndpoint and FailureReason
            4. If ALL endpoints pass, return IsGoodWindow = true
2. EvaluateCompositeSLO(windows []MinuteWindow, config SLOConfig) OverallSLOResult
    1. Process a slice of MinuteWindow records using EvaluateMinuteWindow
    2. Count total GoodWindows (M<sub>good</sub>) and BadWindows (M<sub>bad</sub>)
    3. Calculate achieved composite availability:
    4. AchievedSLO = M<sub>good</sub> / M<sub>total</sub>
    5. Calculate allowed bad windows based on config.TargetCompositeSLO: AllowedBadWindows = ⌊M<sub>total</sub> × (1.0 − TargetCompositeSLO)⌋
    6. Compute RemainingBudget = AllowedBadWindows - BadWindows
    7. Determine PolicyStatus:
        - If RemainingBudget < 0: Return StatusFreezeDeploys
        - Else if RemainingBudget <= int(float64(AllowedBadWindows) * 0.20) (less than 20% budget remaining): Return StatusWarning
        - Else: Return StatusOK
3. PrintReport(windows []MinuteWindow, config SLOConfig)
    1. Run EvaluateCompositeSLO on the windows, and print a formatted summary report showing total windows, bad window count breakdown by endpoint, achieved SLO percentage, remaining budget, and the final PolicyStatus.
4. Write a main() function in a separate file, main.go, that constructs a simulated dataset of 1,000 consecutive 1-minute windows containing:
    - 800 normal windows: All 3 endpoints healthy
    - 150 high-latency windows on /api/syncData: Latency spikes to 150ms (exceeding 100ms threshold)
    - 50 outage windows on /api/createAccount: Availability drops to 80% (exceeding 99% threshold)

    Call PrintReport with those windows and a target SLO of 99.0% (TargetCompositeSLO=0.990). main.go must contain only main(): we will test your report by replacing main.go with our own main() that calls PrintReport with a different dataset and target SLO, so everything else must be in slo_evaluator.go.

## Expected output

When executed with go run . in the directory holding slo_evaluator.go and main.go, your program should produce output matching the following structure:

```
===============================================================
       REALMCRAFT SRE SLO & ERROR BUDGET EVALUATION REPORT
===============================================================
Target Composite SLO    : 99.00%
Total Windows Evaluated : 1000
Good Windows (Passed)   : 800
Bad Windows (Failed)    : 200

Achieved Composite SLO  : 80.00%
Allowed Bad Windows     : 10
Remaining Error Budget  : -190 Bad Minutes

---------------------------------------------------------------
FAILURE BREAKDOWN BY ENDPOINT:
  - /api/syncData: 150 Bad Minutes (Reason: Latency Exceeded)
  - /api/createAccount: 50 Bad Minutes (Reason: Availability Below Target)

---------------------------------------------------------------
OPERATIONAL POLICY DECISION:
  >>> FREEZE_RELEASES: Error Budget Exhausted! Feature Freeze Engaged <<<
===============================================================
```
