package datacenter

import (
	"errors"
	"math"
	"sync"
)

// WorkloadParams represents student-tunable runtime parameters for the ML job.
type WorkloadParams struct {
	BatchSize          int     // Batch size per node (influences memory footprint and TPU utilization)
	MemoryAllocatedGB  float64 // Allocated RAM memory per node in GB
	MemoryBandwidthGBs float64 // Dynamic memory bandwidth usage in GB/s
	TPUUtilization     float64 // Fractional TPU utilization (0.0 to 1.0)
}

// NodeTelemetry represents the computed real-time metrics of a single node in the cluster.
type NodeTelemetry struct {
	ChassisIdleDraw  float64 // Static baseline power draw of motherboard/fans (Watts)
	ComputeDraw      float64 // TPU dynamic active draw (Watts)
	MemoryLeakDraw   float64 // RAM static leakage draw (Watts)
	MemoryActiveDraw float64 // RAM dynamic read/write draw (Watts)
	TotalNodePower   float64 // Total power drawn by this single host (Watts)
}

// ClusterMetrics represents the aggregated metrics for the entire cluster.
type ClusterMetrics struct {
	TotalNodes          int
	TotalITPowerWatts   float64 // Raw IT load (P_IT)
	CoolingPowerWatts   float64 // Non-linear cooling load (P_cooling)
	StaticFacilityWatts float64 // Auxiliary loads like lights, distribution losses (P_static)
	TotalFacilityWatts  float64 // Total power drawn from the substation (P_total)
	PUE                 float64 // Power Usage Effectiveness (P_total / P_IT)
}

// PUESimulator implements a concurrent-safe data center efficiency simulator.
type PUESimulator struct {
	sync.RWMutex
	TotalNodes          int
	StaticFacilityWatts float64
	CoolingAlpha        float64 // Linear cooling overhead coefficient
	CoolingBeta         float64 // Quadratic thermal inefficiency coefficient
}

// Per-node power model constants from Section 2 of the assignment.
const (
	chassisIdleWatts     = 100.0 // fixed motherboard, NIC, and fan draw
	tpuPeakWatts         = 350.0 // TPU draw at 100% utilization
	memoryLeakWattsPerGB = 0.35  // static leakage per allocated GB
	memoryActiveWattsGBs = 0.15  // dynamic draw per GB/s of bandwidth

	// FindOptimalMemoryConfig hints.
	bandwidthPerGB   = 7.5    // MemoryBandwidthGBs = gb * 7.5
	epochWorkSeconds = 1000.0 // Duration = 1000.0 / utilization
)

// NewPUESimulator initializes a simulator with Google-scale data center constants.
func NewPUESimulator(nodes int, staticFacility float64) *PUESimulator {
	return &PUESimulator{
		TotalNodes:          nodes,
		StaticFacilityWatts: staticFacility,
		CoolingAlpha:        0.04,   // Baseline cooling overhead (4% of IT load)
		CoolingBeta:         1.2e-8, // Quadratic coefficient representing thermal resistance buildup
	}
}

// CalculateNodePower computes the telemetry for a single server node based on runtime parameters.
// Returns an error if TPU utilization is outside [0.0, 1.0] or if memory parameters are negative.
func (sim *PUESimulator) CalculateNodePower(params WorkloadParams) (NodeTelemetry, error) {
	if params.TPUUtilization < 0.0 || params.TPUUtilization > 1.0 || math.IsNaN(params.TPUUtilization) {
		return NodeTelemetry{}, errors.New("TPU utilization must be within [0.0, 1.0]")
	}
	if params.MemoryAllocatedGB < 0.0 {
		return NodeTelemetry{}, errors.New("allocated memory must not be negative")
	}
	if params.MemoryBandwidthGBs < 0.0 {
		return NodeTelemetry{}, errors.New("memory bandwidth must not be negative")
	}

	tel := NodeTelemetry{
		ChassisIdleDraw:  chassisIdleWatts,
		ComputeDraw:      params.TPUUtilization * tpuPeakWatts,
		MemoryLeakDraw:   params.MemoryAllocatedGB * memoryLeakWattsPerGB,
		MemoryActiveDraw: params.MemoryBandwidthGBs * memoryActiveWattsGBs,
	}
	tel.TotalNodePower = tel.ChassisIdleDraw + tel.ComputeDraw + tel.MemoryLeakDraw + tel.MemoryActiveDraw
	return tel, nil
}

// simulateLocked does the cluster roll-up. The caller must hold at least a read lock;
// keeping the lock outside lets FindOptimalMemoryConfig reuse it without re-locking.
func (sim *PUESimulator) simulateLocked(params WorkloadParams) (ClusterMetrics, error) {
	node, err := sim.CalculateNodePower(params)
	if err != nil {
		return ClusterMetrics{}, err
	}

	it := node.TotalNodePower * float64(sim.TotalNodes)
	cooling := sim.CoolingAlpha*it + sim.CoolingBeta*it*it
	total := it + cooling + sim.StaticFacilityWatts

	metrics := ClusterMetrics{
		TotalNodes:          sim.TotalNodes,
		TotalITPowerWatts:   it,
		CoolingPowerWatts:   cooling,
		StaticFacilityWatts: sim.StaticFacilityWatts,
		TotalFacilityWatts:  total,
	}
	if it > 0 {
		metrics.PUE = total / it
	} else {
		metrics.PUE = math.Inf(1)
	}
	return metrics, nil
}

// SimulateClusterEfficiency aggregates node telemetry and computes overall cluster PUE.
func (sim *PUESimulator) SimulateClusterEfficiency(params WorkloadParams) (ClusterMetrics, error) {
	sim.RLock()
	defer sim.RUnlock()
	return sim.simulateLocked(params)
}

// FindOptimalMemoryConfig uses a gradient search to locate the allocated memory footprint
// that minimizes overall energy consumed per batch epoch (maximizing training velocity per Watt-hour).
//
// Arguments:
//   - minGB, maxGB: Range of memory configurations to test (e.g., 16GB to 128GB)
//   - stepGB: Step increment for the search (e.g., 16GB increments)
//   - tpuUtilFunc: A closure mapping allocated memory capacity to expected TPU utilization.
//
// Returns:
//   - Optimal allocated memory GB
//   - The corresponding cluster PUE at that configuration
//   - The minimized energy consumed per epoch (Joules)
func (sim *PUESimulator) FindOptimalMemoryConfig(
	minGB, maxGB float64,
	stepGB float64,
	tpuUtilFunc func(gb float64) float64,
) (optimalGB float64, correspondingPUE float64, minEnergyJoules float64) {
	sim.RLock()
	defer sim.RUnlock()

	if stepGB <= 0 || minGB > maxGB {
		return 0.0, 0.0, 0.0
	}

	minEnergyJoules = math.Inf(1)
	for gb := minGB; gb <= maxGB; gb += stepGB {
		util := tpuUtilFunc(gb)
		if util <= 0 {
			continue // no progress is made, so the epoch never finishes
		}
		metrics, err := sim.simulateLocked(WorkloadParams{
			MemoryAllocatedGB:  gb,
			MemoryBandwidthGBs: gb * bandwidthPerGB,
			TPUUtilization:     util,
		})
		if err != nil {
			continue
		}
		duration := epochWorkSeconds / util
		energy := metrics.TotalFacilityWatts * duration
		if energy < minEnergyJoules {
			optimalGB, correspondingPUE, minEnergyJoules = gb, metrics.PUE, energy
		}
	}
	if math.IsInf(minEnergyJoules, 1) {
		return 0.0, 0.0, 0.0
	}
	return optimalGB, correspondingPUE, minEnergyJoules
}
