package benchmark

import (
	"math"
	"runtime"
	"sort"

	"pathfinding-backend/algorithms"
	"pathfinding-backend/graph"
)

// AlgorithmBenchmarkMetrics summarizes fair benchmark results for an algorithm.
type AlgorithmBenchmarkMetrics struct {
	Algorithm          string  `json:"algorithm"`
	Category           string  `json:"category"` // "Road Network" or "Uniform 2D Grid"
	Found              bool    `json:"found"`
	TotalDistanceM     float64 `json:"total_distance_m"`
	TravelTimeS        float64 `json:"travel_time_s,omitempty"`
	AvgSpeedKmh        float64 `json:"avg_speed_kmh,omitempty"`
	OptimalityRatio    float64 `json:"optimality_ratio"` // cost / optimalCost
	IsOptimal          bool    `json:"is_optimal"`
	
	// Runtime statistics across iterations
	MedianTimeNs       int64   `json:"median_time_ns"`
	MinTimeNs          int64   `json:"min_time_ns"`
	MaxTimeNs          int64   `json:"max_time_ns"`
	MedianTimeUs       float64 `json:"median_time_us"`
	MedianTimeMs       float64 `json:"median_time_ms"`
	SpeedupFactor      float64 `json:"speedup_factor"` // relative to baseline (Dijkstra)

	SettledNodes       int     `json:"settled_nodes"`
	RelaxedEdges       int     `json:"relaxed_edges"`
	MemoryAllocBytes   uint64  `json:"memory_alloc_bytes"`
	PreprocessingTimeMs float64 `json:"preprocessing_time_ms,omitempty"`
}

// BenchmarkSuiteResult contains comparative benchmark results for all algorithms.
type BenchmarkSuiteResult struct {
	Timestamp      string                      `json:"timestamp"`
	Iterations     int                         `json:"iterations"`
	StartNodeID    graph.NodeID                `json:"start_node_id"`
	TargetNodeID   graph.NodeID                `json:"target_node_id"`
	StartCoord     [2]float64                  `json:"start_coord"`
	TargetCoord    [2]float64                  `json:"target_coord"`
	RoadResults    []AlgorithmBenchmarkMetrics `json:"road_results"`
	GridResults    []AlgorithmBenchmarkMetrics `json:"grid_results"`
}

// Benchmarker manages fair and isolated benchmark execution.
type Benchmarker struct {
	Graph *graph.Graph
	Grid  *graph.GridGraph
	CH    *algorithms.ContractionHierarchies
}

// NewBenchmarker creates a benchmarker instance.
func NewBenchmarker(g *graph.Graph, grid *graph.GridGraph, ch *algorithms.ContractionHierarchies) *Benchmarker {
	return &Benchmarker{
		Graph: g,
		Grid:  grid,
		CH:    ch,
	}
}

// RunRoadBenchmark runs all road network algorithms under strictly identical conditions.
func (b *Benchmarker) RunRoadBenchmark(start, target graph.NodeID, iterations int) []AlgorithmBenchmarkMetrics {
	if iterations <= 0 {
		iterations = 5
	}

	// 1. Run Dijkstra as ground-truth optimal baseline
	dijkstraMetrics := b.benchmarkRoadAlgo("Dijkstra", func() *algorithms.PathResult {
		return algorithms.Dijkstra(b.Graph, start, target, false)
	}, iterations)
	dijkstraMetrics.OptimalityRatio = 1.0
	dijkstraMetrics.SpeedupFactor = 1.0
	dijkstraMetrics.IsOptimal = true

	optimalDist := dijkstraMetrics.TotalDistanceM

	// 2. Bidirektionaler Dijkstra
	biDijkstraMetrics := b.benchmarkRoadAlgo("Bidirektionaler Dijkstra", func() *algorithms.PathResult {
		return algorithms.BidirectionalDijkstra(b.Graph, start, target, false)
	}, iterations)
	if optimalDist > 0 {
		biDijkstraMetrics.OptimalityRatio = biDijkstraMetrics.TotalDistanceM / optimalDist
	}
	if dijkstraMetrics.MedianTimeNs > 0 && biDijkstraMetrics.MedianTimeNs > 0 {
		biDijkstraMetrics.SpeedupFactor = float64(dijkstraMetrics.MedianTimeNs) / float64(biDijkstraMetrics.MedianTimeNs)
	}
	biDijkstraMetrics.IsOptimal = math.Abs(biDijkstraMetrics.TotalDistanceM-optimalDist) < 1.0

	// 3. Standard A*
	astarMetrics := b.benchmarkRoadAlgo("Standard A*", func() *algorithms.PathResult {
		return algorithms.AStar(b.Graph, start, target, false)
	}, iterations)
	if optimalDist > 0 {
		astarMetrics.OptimalityRatio = astarMetrics.TotalDistanceM / optimalDist
	}
	if dijkstraMetrics.MedianTimeNs > 0 && astarMetrics.MedianTimeNs > 0 {
		astarMetrics.SpeedupFactor = float64(dijkstraMetrics.MedianTimeNs) / float64(astarMetrics.MedianTimeNs)
	}
	astarMetrics.IsOptimal = math.Abs(astarMetrics.TotalDistanceM-optimalDist) < 1.0

	// 4. Bidirektionaler A*
	biAstarMetrics := b.benchmarkRoadAlgo("Bidirektionaler A*", func() *algorithms.PathResult {
		return algorithms.BidirectionalAStar(b.Graph, start, target, false)
	}, iterations)
	if optimalDist > 0 {
		biAstarMetrics.OptimalityRatio = biAstarMetrics.TotalDistanceM / optimalDist
	}
	if dijkstraMetrics.MedianTimeNs > 0 && biAstarMetrics.MedianTimeNs > 0 {
		biAstarMetrics.SpeedupFactor = float64(dijkstraMetrics.MedianTimeNs) / float64(biAstarMetrics.MedianTimeNs)
	}
	biAstarMetrics.IsOptimal = math.Abs(biAstarMetrics.TotalDistanceM-optimalDist) < 1.0

	// 5. Weighted A*
	wAstarMetrics := b.benchmarkRoadAlgo("Weighted A*", func() *algorithms.PathResult {
		return algorithms.WeightedAStar(b.Graph, start, target, 2.5, false)
	}, iterations)
	if optimalDist > 0 {
		wAstarMetrics.OptimalityRatio = wAstarMetrics.TotalDistanceM / optimalDist
	}
	if dijkstraMetrics.MedianTimeNs > 0 && wAstarMetrics.MedianTimeNs > 0 {
		wAstarMetrics.SpeedupFactor = float64(dijkstraMetrics.MedianTimeNs) / float64(wAstarMetrics.MedianTimeNs)
	}
	wAstarMetrics.IsOptimal = math.Abs(wAstarMetrics.TotalDistanceM-optimalDist) < 1.0

	// 6. Contraction Hierarchies (CH)
	var chMetrics AlgorithmBenchmarkMetrics
	if b.CH != nil {
		chMetrics = b.benchmarkRoadAlgo("Contraction Hierarchies (CH)", func() *algorithms.PathResult {
			return b.CH.Query(start, target, false)
		}, iterations)
		chMetrics.PreprocessingTimeMs = float64(b.CH.PreprocTime.Nanoseconds()) / 1e6
		if optimalDist > 0 {
			chMetrics.OptimalityRatio = chMetrics.TotalDistanceM / optimalDist
		}
		if dijkstraMetrics.MedianTimeNs > 0 && chMetrics.MedianTimeNs > 0 {
			chMetrics.SpeedupFactor = float64(dijkstraMetrics.MedianTimeNs) / float64(chMetrics.MedianTimeNs)
		}
		chMetrics.IsOptimal = true
	}

	results := []AlgorithmBenchmarkMetrics{
		dijkstraMetrics,
		biDijkstraMetrics,
		astarMetrics,
		biAstarMetrics,
		wAstarMetrics,
	}
	if b.CH != nil {
		results = append(results, chMetrics)
	}
	return results
}

// RunGridBenchmark runs uniform grid algorithms under strictly identical conditions.
func (b *Benchmarker) RunGridBenchmark(start, target graph.GridPoint, iterations int) []AlgorithmBenchmarkMetrics {
	if iterations <= 0 {
		iterations = 5
	}

	// 1. Grid Dijkstra (Baseline)
	dijkstraMetrics := b.benchmarkGridAlgo("Dijkstra", func() *algorithms.PathResult {
		return algorithms.GridAStar(b.Grid, start, target, 0, false)
	}, iterations)
	dijkstraMetrics.OptimalityRatio = 1.0
	dijkstraMetrics.SpeedupFactor = 1.0
	dijkstraMetrics.IsOptimal = true

	optimalDist := dijkstraMetrics.TotalDistanceM

	// 2. Bidirektionaler Dijkstra
	biDijkstraMetrics := b.benchmarkGridAlgo("Bidirektionaler Dijkstra", func() *algorithms.PathResult {
		return algorithms.GridBidirectional(b.Grid, start, target, 0, false)
	}, iterations)
	if optimalDist > 0 {
		biDijkstraMetrics.OptimalityRatio = biDijkstraMetrics.TotalDistanceM / optimalDist
	}
	if dijkstraMetrics.MedianTimeNs > 0 && biDijkstraMetrics.MedianTimeNs > 0 {
		biDijkstraMetrics.SpeedupFactor = float64(dijkstraMetrics.MedianTimeNs) / float64(biDijkstraMetrics.MedianTimeNs)
	}
	biDijkstraMetrics.IsOptimal = math.Abs(biDijkstraMetrics.TotalDistanceM-optimalDist) < 1e-4

	// 3. Grid Standard A*
	astarMetrics := b.benchmarkGridAlgo("Standard A*", func() *algorithms.PathResult {
		return algorithms.GridAStar(b.Grid, start, target, 1.0, false)
	}, iterations)
	if optimalDist > 0 {
		astarMetrics.OptimalityRatio = astarMetrics.TotalDistanceM / optimalDist
	}
	if dijkstraMetrics.MedianTimeNs > 0 && astarMetrics.MedianTimeNs > 0 {
		astarMetrics.SpeedupFactor = float64(dijkstraMetrics.MedianTimeNs) / float64(astarMetrics.MedianTimeNs)
	}
	astarMetrics.IsOptimal = math.Abs(astarMetrics.TotalDistanceM-optimalDist) < 1e-4

	// 4. Bidirektionaler A*
	biAstarMetrics := b.benchmarkGridAlgo("Bidirektionaler A*", func() *algorithms.PathResult {
		return algorithms.GridBidirectional(b.Grid, start, target, 1.0, false)
	}, iterations)
	if optimalDist > 0 {
		biAstarMetrics.OptimalityRatio = biAstarMetrics.TotalDistanceM / optimalDist
	}
	if dijkstraMetrics.MedianTimeNs > 0 && biAstarMetrics.MedianTimeNs > 0 {
		biAstarMetrics.SpeedupFactor = float64(dijkstraMetrics.MedianTimeNs) / float64(biAstarMetrics.MedianTimeNs)
	}
	biAstarMetrics.IsOptimal = math.Abs(biAstarMetrics.TotalDistanceM-optimalDist) < 1e-4

	// 5. Grid Weighted A*
	wAstarMetrics := b.benchmarkGridAlgo("Weighted A*", func() *algorithms.PathResult {
		return algorithms.GridAStar(b.Grid, start, target, 2.0, false)
	}, iterations)
	if optimalDist > 0 {
		wAstarMetrics.OptimalityRatio = wAstarMetrics.TotalDistanceM / optimalDist
	}
	if dijkstraMetrics.MedianTimeNs > 0 && wAstarMetrics.MedianTimeNs > 0 {
		wAstarMetrics.SpeedupFactor = float64(dijkstraMetrics.MedianTimeNs) / float64(wAstarMetrics.MedianTimeNs)
	}
	wAstarMetrics.IsOptimal = math.Abs(wAstarMetrics.TotalDistanceM-optimalDist) < 1e-4

	// 6. Jump Point Search (JPS)
	jpsMetrics := b.benchmarkGridAlgo("Jump Point Search (JPS)", func() *algorithms.PathResult {
		return algorithms.JPS(b.Grid, start, target, false)
	}, iterations)
	if optimalDist > 0 {
		jpsMetrics.OptimalityRatio = jpsMetrics.TotalDistanceM / optimalDist
	}
	if dijkstraMetrics.MedianTimeNs > 0 && jpsMetrics.MedianTimeNs > 0 {
		jpsMetrics.SpeedupFactor = float64(dijkstraMetrics.MedianTimeNs) / float64(jpsMetrics.MedianTimeNs)
	}
	jpsMetrics.IsOptimal = true

	return []AlgorithmBenchmarkMetrics{
		dijkstraMetrics,
		biDijkstraMetrics,
		astarMetrics,
		biAstarMetrics,
		wAstarMetrics,
		jpsMetrics,
	}
}

func (b *Benchmarker) benchmarkRoadAlgo(name string, runner func() *algorithms.PathResult, iterations int) AlgorithmBenchmarkMetrics {
	// Warm-up run to populate instruction/data caches
	_ = runner()

	times := make([]int64, iterations)
	var lastResult *algorithms.PathResult

	for i := 0; i < iterations; i++ {
		// Clean isolation: force GC before timing
		runtime.GC()
		res := runner()
		times[i] = res.ExecutionTimeNs
		lastResult = res
	}

	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	medianNs := times[iterations/2]

	return AlgorithmBenchmarkMetrics{
		Algorithm:        name,
		Category:         "Road Network",
		Found:            lastResult.Found,
		TotalDistanceM:   lastResult.TotalDistance,
		TravelTimeS:      lastResult.TravelTimeS,
		AvgSpeedKmh:      lastResult.AvgSpeedKmh,
		SettledNodes:     lastResult.SettledNodes,
		RelaxedEdges:     lastResult.RelaxedEdges,
		MemoryAllocBytes: lastResult.MemoryAllocBytes,
		MedianTimeNs:     medianNs,
		MinTimeNs:        times[0],
		MaxTimeNs:        times[iterations-1],
		MedianTimeUs:     float64(medianNs) / 1000.0,
		MedianTimeMs:     float64(medianNs) / 1e6,
	}
}

func (b *Benchmarker) benchmarkGridAlgo(name string, runner func() *algorithms.PathResult, iterations int) AlgorithmBenchmarkMetrics {
	_ = runner()

	times := make([]int64, iterations)
	var lastResult *algorithms.PathResult

	for i := 0; i < iterations; i++ {
		runtime.GC()
		res := runner()
		times[i] = res.ExecutionTimeNs
		lastResult = res
	}

	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	medianNs := times[iterations/2]

	return AlgorithmBenchmarkMetrics{
		Algorithm:        name,
		Category:         "Uniform 2D Grid",
		Found:            lastResult.Found,
		TotalDistanceM:   lastResult.TotalDistance,
		SettledNodes:     lastResult.SettledNodes,
		RelaxedEdges:     lastResult.RelaxedEdges,
		MemoryAllocBytes: lastResult.MemoryAllocBytes,
		MedianTimeNs:     medianNs,
		MinTimeNs:        times[0],
		MaxTimeNs:        times[iterations-1],
		MedianTimeUs:     float64(medianNs) / 1000.0,
		MedianTimeMs:     float64(medianNs) / 1e6,
	}
}
