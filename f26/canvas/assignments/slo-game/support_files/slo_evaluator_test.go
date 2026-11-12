package main

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

// testConfig is the configuration from the assignment: the three endpoint
// thresholds and a 99.0% composite target.
func testConfig() SLOConfig {
	return SLOConfig{
		TargetCompositeSLO: 0.990,
		EndpointRules: map[string]EndpointThreshold{
			"/api/createAccount": {MinAvailability: 0.990, MaxP95LatencyMs: 500.0},
			"/api/authenticate":  {MinAvailability: 0.990, MaxP95LatencyMs: 200.0},
			"/api/syncData":      {MinAvailability: 0.999, MaxP95LatencyMs: 100.0},
		},
	}
}

// healthyWindow is one minute where every endpoint is inside its thresholds.
func healthyWindow(id int) MinuteWindow {
	return MinuteWindow{
		WindowID:  id,
		Timestamp: time.Date(2026, 11, 2, 13, 0, 0, 0, time.UTC).Add(time.Duration(id) * time.Minute),
		Metrics: map[string]EndpointMetrics{
			"/api/createAccount": {Endpoint: "/api/createAccount", TotalRequests: 100, GoodRequests: 100, P95LatencyMs: 250.0},
			"/api/authenticate":  {Endpoint: "/api/authenticate", TotalRequests: 1000, GoodRequests: 998, P95LatencyMs: 120.0},
			"/api/syncData":      {Endpoint: "/api/syncData", TotalRequests: 100000, GoodRequests: 99950, P95LatencyMs: 45.0},
		},
	}
}

func setMetric(w MinuteWindow, endpoint string, total, good int, p95 float64) MinuteWindow {
	w.Metrics[endpoint] = EndpointMetrics{Endpoint: endpoint, TotalRequests: total, GoodRequests: good, P95LatencyMs: p95}
	return w
}

// simulatedWindows builds the dataset main() is asked to construct: 1,000
// windows, 150 with a latency spike on /api/syncData and 50 with an
// availability drop on /api/createAccount, none overlapping.
func simulatedWindows() []MinuteWindow {
	windows := make([]MinuteWindow, 1000)
	for i := range windows {
		w := healthyWindow(i + 1)
		if i >= 100 && i < 250 {
			w = setMetric(w, "/api/syncData", 100000, 99950, 150.0)
		}
		if i >= 500 && i < 550 {
			w = setMetric(w, "/api/createAccount", 100, 80, 250.0)
		}
		windows[i] = w
	}
	return windows
}

func TestHealthyWindowIsGood(t *testing.T) {
	res := EvaluateMinuteWindow(healthyWindow(7), testConfig())
	if !res.IsGoodWindow {
		t.Fatalf("all endpoints are within their thresholds, but IsGoodWindow is false (FailedEndpoint=%q FailureReason=%q)", res.FailedEndpoint, res.FailureReason)
	}
	if res.FailedEndpoint != "" {
		t.Errorf("a good window must leave FailedEndpoint empty, got %q", res.FailedEndpoint)
	}
	if res.WindowID != 7 {
		t.Errorf("WindowID should be copied from the window: want 7, got %d", res.WindowID)
	}
}

func TestLowAvailabilityIsBad(t *testing.T) {
	w := setMetric(healthyWindow(1), "/api/createAccount", 100, 80, 250.0)
	res := EvaluateMinuteWindow(w, testConfig())
	if res.IsGoodWindow {
		t.Fatal("/api/createAccount at 80% availability is below its 99.0% threshold, but the window was marked good")
	}
	if res.FailedEndpoint != "/api/createAccount" {
		t.Errorf("FailedEndpoint should be /api/createAccount, got %q", res.FailedEndpoint)
	}
	if res.FailureReason == "" {
		t.Error("FailureReason must be set on a bad window")
	}
}

func TestHighLatencyIsBad(t *testing.T) {
	w := setMetric(healthyWindow(1), "/api/syncData", 100000, 99950, 150.0)
	res := EvaluateMinuteWindow(w, testConfig())
	if res.IsGoodWindow {
		t.Fatal("/api/syncData at P95 150ms is above its 100ms threshold, but the window was marked good")
	}
	if res.FailedEndpoint != "/api/syncData" {
		t.Errorf("FailedEndpoint should be /api/syncData, got %q", res.FailedEndpoint)
	}
	if res.FailureReason == "" {
		t.Error("FailureReason must be set on a bad window")
	}
}

func TestMissingEndpointIsBad(t *testing.T) {
	w := healthyWindow(1)
	delete(w.Metrics, "/api/authenticate")
	res := EvaluateMinuteWindow(w, testConfig())
	if res.IsGoodWindow {
		t.Fatal("/api/authenticate has no telemetry in the window; that is an omission failure, but the window was marked good")
	}
	if res.FailedEndpoint != "/api/authenticate" {
		t.Errorf("FailedEndpoint should be the missing /api/authenticate, got %q", res.FailedEndpoint)
	}

	w = setMetric(healthyWindow(2), "/api/createAccount", 0, 0, 0.0)
	res = EvaluateMinuteWindow(w, testConfig())
	if res.IsGoodWindow {
		t.Fatal("/api/createAccount has TotalRequests == 0; that is an omission failure, but the window was marked good")
	}
	if res.FailedEndpoint != "/api/createAccount" {
		t.Errorf("FailedEndpoint should be /api/createAccount with zero requests, got %q", res.FailedEndpoint)
	}
}

func TestThresholdBoundaries(t *testing.T) {
	cfg := testConfig()
	// exactly at the threshold passes: the checks are strictly < and >
	w := setMetric(healthyWindow(1), "/api/createAccount", 100, 99, 500.0)
	w = setMetric(w, "/api/authenticate", 1000, 990, 200.0)
	w = setMetric(w, "/api/syncData", 100000, 99900, 100.0)
	if res := EvaluateMinuteWindow(w, cfg); !res.IsGoodWindow {
		t.Errorf("availability exactly equal to MinAvailability and latency exactly equal to MaxP95LatencyMs must pass, but got FailedEndpoint=%q FailureReason=%q", res.FailedEndpoint, res.FailureReason)
	}
	// one request below the line fails
	w = setMetric(healthyWindow(2), "/api/authenticate", 1000, 989, 120.0)
	if res := EvaluateMinuteWindow(w, cfg); res.IsGoodWindow || res.FailedEndpoint != "/api/authenticate" {
		t.Errorf("/api/authenticate at 98.9%% is below 99.0%%; want a bad window for /api/authenticate, got good=%v FailedEndpoint=%q", res.IsGoodWindow, res.FailedEndpoint)
	}
	// one millisecond over the line fails
	w = setMetric(healthyWindow(3), "/api/createAccount", 100, 100, 501.0)
	if res := EvaluateMinuteWindow(w, cfg); res.IsGoodWindow || res.FailedEndpoint != "/api/createAccount" {
		t.Errorf("/api/createAccount at P95 501ms is above 500ms; want a bad window for /api/createAccount, got good=%v FailedEndpoint=%q", res.IsGoodWindow, res.FailedEndpoint)
	}
}

func TestCompositeCounts(t *testing.T) {
	res := EvaluateCompositeSLO(simulatedWindows(), testConfig())
	if res.TotalWindows != 1000 {
		t.Errorf("TotalWindows: want 1000, got %d", res.TotalWindows)
	}
	if res.GoodWindows != 800 {
		t.Errorf("GoodWindows: want 800, got %d", res.GoodWindows)
	}
	if res.BadWindows != 200 {
		t.Errorf("BadWindows: want 200, got %d", res.BadWindows)
	}
	if math.Abs(res.AchievedSLO-0.80) > 1e-9 {
		t.Errorf("AchievedSLO = GoodWindows / TotalWindows: want 0.80, got %v", res.AchievedSLO)
	}
}

func TestCompositeBudget(t *testing.T) {
	res := EvaluateCompositeSLO(simulatedWindows(), testConfig())
	if res.AllowedBadWindows != 10 {
		t.Errorf("AllowedBadWindows = floor(1000 x (1.0 - 0.990)): want 10, got %d", res.AllowedBadWindows)
	}
	if res.RemainingBudget != -190 {
		t.Errorf("RemainingBudget = AllowedBadWindows - BadWindows: want -190, got %d", res.RemainingBudget)
	}
	if res.PolicyStatus != StatusFreezeDeploys {
		t.Errorf("a negative RemainingBudget must return StatusFreezeDeploys, got %q", res.PolicyStatus)
	}

	// a 28-day window at the 99.9% target from the written part of the homework
	cfg := testConfig()
	cfg.TargetCompositeSLO = 0.999
	windows := make([]MinuteWindow, 40320)
	for i := range windows {
		windows[i] = healthyWindow(i + 1)
	}
	res = EvaluateCompositeSLO(windows, cfg)
	if res.AllowedBadWindows != 40 {
		t.Errorf("AllowedBadWindows = floor(40320 x (1.0 - 0.999)): want 40, got %d", res.AllowedBadWindows)
	}
	if res.RemainingBudget != 40 {
		t.Errorf("RemainingBudget with no bad windows: want 40, got %d", res.RemainingBudget)
	}
	if res.PolicyStatus != StatusOK {
		t.Errorf("a full error budget must return StatusOK, got %q", res.PolicyStatus)
	}
}

func TestPolicyStatus(t *testing.T) {
	cfg := testConfig() // 1000 windows at 99.0% allow 10 bad windows; 20% of that is 2
	cases := []struct {
		bad  int
		want OperationalStatus
	}{
		{0, StatusOK},
		{7, StatusOK},             // 3 remaining > 2
		{8, StatusWarning},        // 2 remaining <= 2
		{10, StatusWarning},       // 0 remaining <= 2
		{11, StatusFreezeDeploys}, // -1 remaining
	}
	for _, c := range cases {
		windows := make([]MinuteWindow, 1000)
		for i := range windows {
			windows[i] = healthyWindow(i + 1)
			if i < c.bad {
				windows[i] = setMetric(windows[i], "/api/createAccount", 100, 80, 250.0)
			}
		}
		res := EvaluateCompositeSLO(windows, cfg)
		if res.BadWindows != c.bad {
			t.Errorf("%d bad windows: BadWindows reported as %d", c.bad, res.BadWindows)
		}
		if res.PolicyStatus != c.want {
			t.Errorf("%d bad windows of 10 allowed (RemainingBudget %d): want %q, got %q", c.bad, 10-c.bad, c.want, res.PolicyStatus)
		}
	}
}

// runProgram runs `go run .` in dir and returns its combined output.
func runProgram(t *testing.T, dir string, args ...string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", append([]string{"run", "."}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run . failed in %s: %v\n%s", dir, err, out)
	}
	return out
}

// reportCheck is one thing the report must contain. re decides pass/fail;
// want is what the line should look like, and find picks out the lines of
// the program's output to show when re does not match.
type reportCheck struct {
	what string
	want string
	find string
	re   string
}

// labelCheck checks a "Label : value" line of the report.
func labelCheck(label, labelRe, value, valueRe string) reportCheck {
	return reportCheck{label + " line", fmt.Sprintf("%-23s : %s", label, value), labelRe, labelRe + `\s*:\s*` + valueRe}
}

func breakdownCheck(endpoint string, minutes int) reportCheck {
	ep := regexp.QuoteMeta(endpoint)
	return reportCheck{endpoint + " breakdown line", fmt.Sprintf("  - %s: %d Bad Minutes (Reason: ...)", endpoint, minutes),
		ep, fmt.Sprintf(`%s[^\n]*\b%d Bad Minutes`, ep, minutes)}
}

func policyCheck(status OperationalStatus) reportCheck {
	return reportCheck{"policy decision", fmt.Sprintf("  >>> %s <<<", status),
		`STATUS_|FREEZE_|>>>`, regexp.QuoteMeta(string(status))}
}

func reportChecks(target string, total, good, bad int, achieved string, allowed, remaining int, status OperationalStatus) []reportCheck {
	return []reportCheck{
		labelCheck("Target Composite SLO", `Target Composite SLO`, target, regexp.QuoteMeta(target)),
		labelCheck("Total Windows Evaluated", `Total Windows Evaluated`, fmt.Sprint(total), fmt.Sprintf(`%d\b`, total)),
		labelCheck("Good Windows (Passed)", `Good Windows \(Passed\)`, fmt.Sprint(good), fmt.Sprintf(`%d\b`, good)),
		labelCheck("Bad Windows (Failed)", `Bad Windows \(Failed\)`, fmt.Sprint(bad), fmt.Sprintf(`%d\b`, bad)),
		labelCheck("Achieved Composite SLO", `Achieved Composite SLO`, achieved, regexp.QuoteMeta(achieved)),
		labelCheck("Allowed Bad Windows", `Allowed Bad Windows`, fmt.Sprint(allowed), fmt.Sprintf(`%d\b`, allowed)),
		labelCheck("Remaining Error Budget", `Remaining Error Budget`, fmt.Sprintf("%d Bad Minutes", remaining), fmt.Sprintf(`%d\b`, remaining)),
		policyCheck(status),
	}
}

func checkReport(t *testing.T, out []byte, checks []reportCheck) {
	t.Helper()
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	var b strings.Builder
	failed := 0
	for _, c := range checks {
		if regexp.MustCompile(c.re).Match(out) {
			continue
		}
		failed++
		fmt.Fprintf(&b, "\nWRONG: %s\n  expected:\n    %s\n  your output:\n", c.what, c.want)
		find := regexp.MustCompile(c.find)
		found := false
		for _, l := range lines {
			if find.MatchString(l) {
				fmt.Fprintf(&b, "    %s\n", l)
				found = true
			}
		}
		if !found {
			b.WriteString("    (no such line)\n")
		}
	}
	if failed > 0 {
		fmt.Fprintf(&b, "\nyour full report was:\n%s\n", bytes.TrimRight(out, "\n"))
		t.Errorf("%d of %d report checks failed\n%s", failed, len(checks), b.String())
	}
}

// TestMainReport runs the student's own main.go, which must print the report
// for the assignment's 1,000-window dataset at a 99.0% target.
func TestMainReport(t *testing.T) {
	out := runProgram(t, "../student")
	checks := reportChecks("99.00%", 1000, 800, 200, "80.00%", 10, -190, StatusFreezeDeploys)
	checks = append(checks, breakdownCheck("/api/syncData", 150), breakdownCheck("/api/createAccount", 50))
	checkReport(t, out, checks)
}

// reportScenario describes what the grader's main.go (scenario NAME) must print.
type reportScenario struct {
	name               string
	target             string // formatted percentage
	total, good, bad   int
	achieved           string // formatted percentage
	allowed, remaining int
	breakdown          map[string]int // endpoint -> bad minutes
	status             OperationalStatus
}

// checkScenario runs the grader's main.go with the scenario name and checks
// every number in the report against the scenario.
func checkScenario(t *testing.T, sc reportScenario) {
	t.Helper()
	out := runProgram(t, ".", sc.name)
	checks := reportChecks(sc.target, sc.total, sc.good, sc.bad, sc.achieved, sc.allowed, sc.remaining, sc.status)
	endpoints := make([]string, 0, len(sc.breakdown))
	for endpoint := range sc.breakdown {
		endpoints = append(endpoints, endpoint)
	}
	sort.Strings(endpoints)
	for _, endpoint := range endpoints {
		checks = append(checks, breakdownCheck(endpoint, sc.breakdown[endpoint]))
	}
	checkReport(t, out, checks)
}

// 600 windows at 98.0%: 12 allowed, 7 latency spikes on /api/authenticate and
// 3 availability dips on /api/syncData leave 2, exactly 20% of the budget.
func TestReportWarning600(t *testing.T) {
	checkScenario(t, reportScenario{"warning600", "98.00%", 600, 590, 10, "98.33%", 12, 2,
		map[string]int{"/api/authenticate": 7, "/api/syncData": 3}, StatusWarning})
}

// 5,000 windows at 99.9%: 5 allowed, one latency spike on /api/createAccount
// and one availability dip on /api/syncData leave 3.
func TestReportOK5000(t *testing.T) {
	checkScenario(t, reportScenario{"ok5000", "99.90%", 5000, 4998, 2, "99.96%", 5, 3,
		map[string]int{"/api/createAccount": 1, "/api/syncData": 1}, StatusOK})
}

// 2,000 windows at 95.0%: 100 allowed; 60 latency spikes on /api/syncData, 30
// availability dips on /api/authenticate, and 25 idle minutes (TotalRequests 0)
// on /api/createAccount make 115 bad windows.
func TestReportFreeze2000(t *testing.T) {
	checkScenario(t, reportScenario{"freeze2000", "95.00%", 2000, 1885, 115, "94.25%", 100, -15,
		map[string]int{"/api/syncData": 60, "/api/authenticate": 30, "/api/createAccount": 25}, StatusFreezeDeploys})
}

// 1,440 windows (one day) at 99.9%: floor(1.44) = 1 allowed, one latency spike
// on /api/authenticate uses it all up, and 0 remaining is a warning.
func TestReportWarning1440(t *testing.T) {
	checkScenario(t, reportScenario{"warning1440", "99.90%", 1440, 1439, 1, "99.93%", 1, 0,
		map[string]int{"/api/authenticate": 1}, StatusWarning})
}

// 250 windows at 95.0%: floor(12.5) = 12 allowed; 4 availability dips and one
// minute with no /api/createAccount telemetry at all, plus 2 latency spikes on
// /api/syncData, make 7 bad windows.
func TestReportOK250(t *testing.T) {
	checkScenario(t, reportScenario{"ok250", "95.00%", 250, 243, 7, "97.20%", 12, 5,
		map[string]int{"/api/createAccount": 5, "/api/syncData": 2}, StatusOK})
}

// 5,000 windows at 95.0%: 250 allowed; 200 latency spikes on /api/syncData and
// 60 availability dips on /api/authenticate overspend it by 10.
func TestReportFreeze5000(t *testing.T) {
	checkScenario(t, reportScenario{"freeze5000", "95.00%", 5000, 4740, 260, "94.80%", 250, -10,
		map[string]int{"/api/syncData": 200, "/api/authenticate": 60}, StatusFreezeDeploys})
}
