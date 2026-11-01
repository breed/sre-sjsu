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

// EvaluateMinuteWindow checks every endpoint in the config against its
// thresholds. Any endpoint that is missing, idle, below its availability
// target, or above its latency target makes the whole minute a bad window.
func EvaluateMinuteWindow(window MinuteWindow, config SLOConfig) WindowEvaluationResult {
	for endpoint, rule := range config.EndpointRules {
		m, ok := window.Metrics[endpoint]
		if !ok || m.TotalRequests == 0 {
			return WindowEvaluationResult{WindowID: window.WindowID, FailedEndpoint: endpoint, FailureReason: "Missing Telemetry"}
		}
		availability := float64(m.GoodRequests) / float64(m.TotalRequests)
		if availability < rule.MinAvailability {
			return WindowEvaluationResult{WindowID: window.WindowID, FailedEndpoint: endpoint, FailureReason: "Availability Below Target"}
		}
		if m.P95LatencyMs > rule.MaxP95LatencyMs {
			return WindowEvaluationResult{WindowID: window.WindowID, FailedEndpoint: endpoint, FailureReason: "Latency Exceeded"}
		}
	}
	return WindowEvaluationResult{WindowID: window.WindowID, IsGoodWindow: true}
}

// EvaluateCompositeSLO rolls the per-minute results up into the composite SLO,
// the error budget, and the release policy decision.
func EvaluateCompositeSLO(windows []MinuteWindow, config SLOConfig) OverallSLOResult {
	result := OverallSLOResult{TotalWindows: len(windows)}
	for _, w := range windows {
		if EvaluateMinuteWindow(w, config).IsGoodWindow {
			result.GoodWindows++
		} else {
			result.BadWindows++
		}
	}
	if result.TotalWindows > 0 {
		result.AchievedSLO = float64(result.GoodWindows) / float64(result.TotalWindows)
	}
	result.AllowedBadWindows = int(math.Floor(float64(result.TotalWindows) * (1.0 - config.TargetCompositeSLO)))
	result.RemainingBudget = result.AllowedBadWindows - result.BadWindows
	switch {
	case result.RemainingBudget < 0:
		result.PolicyStatus = StatusFreezeDeploys
	case result.RemainingBudget <= int(float64(result.AllowedBadWindows)*0.20):
		result.PolicyStatus = StatusWarning
	default:
		result.PolicyStatus = StatusOK
	}
	return result
}

// failureBreakdown counts bad minutes per endpoint, remembering the order in
// which endpoints first failed so the report is stable.
type failureBreakdown struct {
	order   []string
	count   map[string]int
	reasons map[string]string
}

func (b *failureBreakdown) add(r WindowEvaluationResult) {
	if b.count == nil {
		b.count = map[string]int{}
		b.reasons = map[string]string{}
	}
	if _, seen := b.count[r.FailedEndpoint]; !seen {
		b.order = append(b.order, r.FailedEndpoint)
		b.reasons[r.FailedEndpoint] = r.FailureReason
	}
	b.count[r.FailedEndpoint]++
}

// PrintReport evaluates the windows against the config and prints the
// summary report: totals, achieved SLO, error budget, the bad minutes per
// endpoint, and the release policy decision.
func PrintReport(windows []MinuteWindow, config SLOConfig) {
	result := EvaluateCompositeSLO(windows, config)
	var breakdown failureBreakdown
	for _, w := range windows {
		if r := EvaluateMinuteWindow(w, config); !r.IsGoodWindow {
			breakdown.add(r)
		}
	}

	fmt.Println("===============================================================")
	fmt.Println("       REALMCRAFT SRE SLO & ERROR BUDGET EVALUATION REPORT")
	fmt.Println("===============================================================")
	fmt.Printf("Target Composite SLO    : %.2f%%\n", config.TargetCompositeSLO*100)
	fmt.Printf("Total Windows Evaluated : %d\n", result.TotalWindows)
	fmt.Printf("Good Windows (Passed)   : %d\n", result.GoodWindows)
	fmt.Printf("Bad Windows (Failed)    : %d\n", result.BadWindows)
	fmt.Println()
	fmt.Printf("Achieved Composite SLO  : %.2f%%\n", result.AchievedSLO*100)
	fmt.Printf("Allowed Bad Windows     : %d\n", result.AllowedBadWindows)
	fmt.Printf("Remaining Error Budget  : %d Bad Minutes\n", result.RemainingBudget)
	fmt.Println()
	fmt.Println("---------------------------------------------------------------")
	fmt.Println("FAILURE BREAKDOWN BY ENDPOINT:")
	for _, endpoint := range breakdown.order {
		fmt.Printf("  - %s: %d Bad Minutes (Reason: %s)\n", endpoint, breakdown.count[endpoint], breakdown.reasons[endpoint])
	}
	fmt.Println()
	fmt.Println("---------------------------------------------------------------")
	fmt.Println("OPERATIONAL POLICY DECISION:")
	fmt.Printf("  >>> %s <<<\n", result.PolicyStatus)
	fmt.Println("===============================================================")
}
