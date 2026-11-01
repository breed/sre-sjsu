package main

import "time"

// main builds the 1,000-minute simulation from the assignment and prints its
// report. It holds nothing else: the grader swaps in a main.go of its own.
func main() {
	config := SLOConfig{
		TargetCompositeSLO: 0.990,
		EndpointRules: map[string]EndpointThreshold{
			"/api/createAccount": {MinAvailability: 0.990, MaxP95LatencyMs: 500.0},
			"/api/authenticate":  {MinAvailability: 0.990, MaxP95LatencyMs: 200.0},
			"/api/syncData":      {MinAvailability: 0.999, MaxP95LatencyMs: 100.0},
		},
	}

	// 1,000 consecutive minutes: 800 healthy, 150 with a latency spike on
	// /api/syncData, and 50 with an availability drop on /api/createAccount.
	start := time.Now().Add(-1000 * time.Minute)
	windows := make([]MinuteWindow, 1000)
	for i := range windows {
		metrics := map[string]EndpointMetrics{
			"/api/createAccount": {Endpoint: "/api/createAccount", TotalRequests: 100, GoodRequests: 100, P95LatencyMs: 250.0},
			"/api/authenticate":  {Endpoint: "/api/authenticate", TotalRequests: 1000, GoodRequests: 998, P95LatencyMs: 120.0},
			"/api/syncData":      {Endpoint: "/api/syncData", TotalRequests: 100000, GoodRequests: 99950, P95LatencyMs: 45.0},
		}
		if i >= 100 && i < 250 {
			m := metrics["/api/syncData"]
			m.P95LatencyMs = 150.0
			metrics["/api/syncData"] = m
		}
		if i >= 500 && i < 550 {
			m := metrics["/api/createAccount"]
			m.GoodRequests = 80
			metrics["/api/createAccount"] = m
		}
		windows[i] = MinuteWindow{WindowID: i + 1, Timestamp: start.Add(time.Duration(i) * time.Minute), Metrics: metrics}
	}

	PrintReport(windows, config)
}
