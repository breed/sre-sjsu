package datacenter

import (
	"math"
	"sync"
	"testing"
)

// TestCalculateNodePower verifies single node power calculations.
func TestCalculateNodePower(t *testing.T) {
	sim := NewPUESimulator(10000, 150000.0)
	// Baseline Run
	params := WorkloadParams{
		BatchSize:          4096,
		MemoryAllocatedGB:  32.0,
		MemoryBandwidthGBs: 240.0,
		TPUUtilization:     0.85,
	}
	tel, err := sim.CalculateNodePower(params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedCompute := 0.85 * 350.0
	expectedLeak := 32.0 * 0.35
	expectedActive := 240.0 * 0.15
	expectedTotal := 100.0 + expectedCompute + expectedLeak + expectedActive
	if math.Abs(tel.ComputeDraw-expectedCompute) > 1e-5 {
		t.Errorf("expected compute draw %.2f, got %.2f", expectedCompute, tel.ComputeDraw)
	}
	if math.Abs(tel.MemoryLeakDraw-expectedLeak) > 1e-5 {
		t.Errorf("expected memory leak draw %.2f, got %.2f", expectedLeak, tel.MemoryLeakDraw)
	}
	if math.Abs(tel.MemoryActiveDraw-expectedActive) > 1e-5 {
		t.Errorf("expected memory active draw %.2f, got %.2f", expectedActive, tel.MemoryActiveDraw)
	}
	if math.Abs(tel.TotalNodePower-expectedTotal) > 1e-5 {
		t.Errorf("expected total node power %.2f, got %.2f", expectedTotal, tel.TotalNodePower)
	}
}

// TestSimulateClusterEfficiency Baseline PUE verification (1.1271)
func TestSimulateClusterEfficiency(t *testing.T) {
	sim := NewPUESimulator(10000, 150000.0)
	params := WorkloadParams{
		BatchSize:          4096,
		MemoryAllocatedGB:  32.0,
		MemoryBandwidthGBs: 240.0,
		TPUUtilization:     0.85,
	}
	metrics, err := sim.SimulateClusterEfficiency(params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedIT := 4447000.0
	expectedCooling := 415189.708 // linear (177.88kW) + quadratic (237.31kW) = 415.19kW
	expectedPUE := 1.127094605
	if math.Abs(metrics.TotalITPowerWatts-expectedIT) > 1e-2 {
		t.Errorf("expected total IT power %.2f, got %.2f", expectedIT, metrics.TotalITPowerWatts)
	}
	if math.Abs(metrics.CoolingPowerWatts-expectedCooling) > 1e-2 {
		t.Errorf("expected cooling power %.2f, got %.2f", expectedCooling, metrics.CoolingPowerWatts)
	}
	if math.Abs(metrics.PUE-expectedPUE) > 1e-5 {
		t.Errorf("expected PUE %.6f, got %.6f", expectedPUE, metrics.PUE)
	}
}

// TestInvalidParameters verifies that the simulator rejects out-of-bounds parameters.
func TestInvalidParameters(t *testing.T) {
	sim := NewPUESimulator(10000, 150000.0)
	// Case 1: Negative TPU Utilization
	_, err := sim.CalculateNodePower(WorkloadParams{TPUUtilization: -0.1})
	if err == nil {
		t.Error("expected error for negative TPU utilization, got nil")
	}
	// Case 2: Out of bounds (>1.0) TPU Utilization
	_, err = sim.CalculateNodePower(WorkloadParams{TPUUtilization: 1.05})
	if err == nil {
		t.Error("expected error for >1.0 TPU utilization, got nil")
	}
	// Case 3: Negative Memory GB
	_, err = sim.CalculateNodePower(WorkloadParams{MemoryAllocatedGB: -8.0, TPUUtilization: 0.5})
	if err == nil {
		t.Error("expected error for negative memory allocation, got nil")
	}
	// Case 4: Negative Bandwidth
	_, err = sim.CalculateNodePower(WorkloadParams{MemoryBandwidthGBs: -150.0, TPUUtilization: 0.5})
	if err == nil {
		t.Error("expected error for negative memory bandwidth, got nil")
	}

	// Case 5: SimulateClusterEfficiency must surface the same validation error
	_, err = sim.SimulateClusterEfficiency(WorkloadParams{TPUUtilization: 1.5})
	if err == nil {
		t.Error("expected SimulateClusterEfficiency to return the validation error, got nil")
	}
}

// TestIdleClusterPUE verifies behavior under complete idle (zero work) conditions.
// Shows the "PUE Paradox" where minimal IT load leads to higher (worse) PUE due to static overheads.
func TestIdleClusterPUE(t *testing.T) {
	sim := NewPUESimulator(10000, 150000.0)
	params := WorkloadParams{
		BatchSize:          0,
		MemoryAllocatedGB:  0.0,
		MemoryBandwidthGBs: 0.0,
		TPUUtilization:     0.0,
	}
	metrics, err := sim.SimulateClusterEfficiency(params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedIT := 1000000.0    // 10,000 * 100W idle chassis = 1 MW
	expectedCooling := 52000.0 // alpha*IT (40kW) + beta*IT^2 (12kW) = 52kW
	expectedPUE := 1.2020      // Total = 1MW (IT) + 52kW (Cooling) + 150kW (Static) = 1.202MW
	if math.Abs(metrics.TotalITPowerWatts-expectedIT) > 1e-5 {
		t.Errorf("expected idle IT power %.2f, got %.2f", expectedIT, metrics.TotalITPowerWatts)
	}
	if math.Abs(metrics.CoolingPowerWatts-expectedCooling) > 1e-5 {
		t.Errorf("expected idle cooling power %.2f, got %.2f", expectedCooling, metrics.CoolingPowerWatts)
	}
	if math.Abs(metrics.PUE-expectedPUE) > 1e-5 {
		t.Errorf("expected idle PUE %.6f, got %.6f", expectedPUE, metrics.PUE)
	}
}

// TestThermalPeakPUE verifies behavior when hardware is running at extreme thermal limits.
// Demonstrates quadratic scaling of cooling overhead under maximum power stress.
func TestThermalPeakPUE(t *testing.T) {
	sim := NewPUESimulator(10000, 150000.0)
	params := WorkloadParams{
		BatchSize:          16384,
		MemoryAllocatedGB:  128.0,
		MemoryBandwidthGBs: 960.0,
		TPUUtilization:     1.0,
	}
	metrics, err := sim.SimulateClusterEfficiency(params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedIT := 6388000.0       // 10,000 nodes * (100W + 350W + 128*0.35W + 960*0.15W) = 6.388 MW
	expectedCooling := 745198.528 // linear (255.52kW) + quadratic (489.68kW) = 745.20kW
	expectedPUE := 1.140137528
	if math.Abs(metrics.TotalITPowerWatts-expectedIT) > 1e-2 {
		t.Errorf("expected peak IT power %.2f, got %.2f", expectedIT, metrics.TotalITPowerWatts)
	}
	if math.Abs(metrics.CoolingPowerWatts-expectedCooling) > 1e-2 {
		t.Errorf("expected peak cooling power %.2f, got %.2f", expectedCooling, metrics.CoolingPowerWatts)
	}
	if math.Abs(metrics.PUE-expectedPUE) > 1e-5 {
		t.Errorf("expected peak PUE %.6f, got %.6f", expectedPUE, metrics.PUE)
	}
}

// TestFindOptimalMemoryConfig verifies gradient search for optimal training configuration.
func TestFindOptimalMemoryConfig(t *testing.T) {
	sim := NewPUESimulator(10000, 150000.0)
	tpuUtilFunc := func(gb float64) float64 {
		if gb <= 0 {
			return 0.1
		}
		util := 0.2 + 0.2*math.Log2(gb)
		if util > 0.95 {
			return 0.95
		}
		return util
	}
	bestGB, bestPUE, minEnergy := sim.FindOptimalMemoryConfig(16.0, 128.0, 16.0, tpuUtilFunc)
	if bestGB <= 0.0 {
		t.Errorf("invalid best memory size found: %.2f", bestGB)
	}
	if bestPUE < 1.0 {
		t.Errorf("invalid best PUE: %.4f", bestPUE)
	}
	if minEnergy <= 0.0 {
		t.Errorf("invalid minimum energy: %.2f", minEnergy)
	}
}

// TestConcurrentReadWrites verifies that the PUESimulator is safe for concurrent access.
// Runs multiple parallel goroutines performing read simulations while adjusting simulator variables.
func TestConcurrentReadWrites(t *testing.T) {
	sim := NewPUESimulator(10000, 150000.0)
	params := WorkloadParams{
		BatchSize:          4096,
		MemoryAllocatedGB:  32.0,
		MemoryBandwidthGBs: 240.0,
		TPUUtilization:     0.85,
	}
	var wg sync.WaitGroup
	const workers = 50
	// Concurrent Readers
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_, _ = sim.SimulateClusterEfficiency(params)
				_ = sim.CalculatePowerConsumptionDummy() // represents concurrent metrics fetch
			}
		}()
	}
	// Concurrent Writers/Modifiers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sim.Lock()
			sim.CoolingAlpha = 0.045 // simulate dynamic adjustments to chiller performance models
			sim.Unlock()
		}()
	}
	wg.Wait()
}

// CalculatePowerConsumptionDummy is a helper for concurrency testing.
func (sim *PUESimulator) CalculatePowerConsumptionDummy() float64 {
	sim.RLock()
	defer sim.RUnlock()
	return sim.StaticFacilityWatts
}

// TestFindOptimalMemoryConfigExact checks that the search returns the exact grid point that
// minimizes energy per epoch, using the bandwidth (gb * 7.5) and duration (1000 / utilization)
// relations from the assignment. Utilization ramps with memory until it saturates at 0.95, so
// the optimum sits in the interior of the range rather than at either end.
func TestFindOptimalMemoryConfigExact(t *testing.T) {
	sim := NewPUESimulator(10000, 150000.0)

	tpuUtilFunc := func(gb float64) float64 {
		util := gb / 80.0
		if util > 0.95 {
			return 0.95
		}
		return util
	}

	cases := []struct {
		stepGB     float64
		wantGB     float64
		wantPUE    float64
		wantEnergy float64
	}{
		{16.0, 80.0, 1.133307956, 6567221368.421},
		{8.0, 72.0, 1.131323739, 6551621475.556},
	}
	for _, c := range cases {
		gb, pue, energy := sim.FindOptimalMemoryConfig(16.0, 128.0, c.stepGB, tpuUtilFunc)
		if math.Abs(gb-c.wantGB) > 1e-9 {
			t.Errorf("step %.0f: expected optimal memory %.0f GB, got %.2f GB", c.stepGB, c.wantGB, gb)
		}
		if math.Abs(pue-c.wantPUE) > 1e-6 {
			t.Errorf("step %.0f: expected PUE %.6f at the optimum, got %.6f", c.stepGB, c.wantPUE, pue)
		}
		if math.Abs(energy-c.wantEnergy) > 1.0 {
			t.Errorf("step %.0f: expected minimum energy %.3f J, got %.3f J", c.stepGB, c.wantEnergy, energy)
		}
	}
}
