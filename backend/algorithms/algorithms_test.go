package algorithms

import (
	"testing"

	"pathfinding-backend/graph"
)

func TestAlgorithmsRoadNetwork(t *testing.T) {
	g := graph.CreateRealisticCityNetwork(50.1109, 8.6821, 3.0, 600)
	t.Logf("Created graph with %d nodes, %d edges", g.NodeCount(), g.EdgeCount())

	start := graph.NodeID(0)
	target := graph.NodeID(g.NodeCount() - 1)

	// Dijkstra
	dRes := Dijkstra(g, start, target, true)
	if !dRes.Found {
		t.Fatalf("Dijkstra failed to find path")
	}
	t.Logf("Dijkstra: dist=%.1fm, time=%dns, settled=%d", dRes.TotalDistance, dRes.ExecutionTimeNs, dRes.SettledNodes)

	// A*
	aRes := AStar(g, start, target, true)
	if !aRes.Found {
		t.Fatalf("A* failed to find path")
	}
	t.Logf("A*: dist=%.1fm, time=%dns, settled=%d", aRes.TotalDistance, aRes.ExecutionTimeNs, aRes.SettledNodes)

	// Weighted A*
	waRes := WeightedAStar(g, start, target, 2.5, true)
	if !waRes.Found {
		t.Fatalf("Weighted A* failed to find path")
	}
	t.Logf("Weighted A*: dist=%.1fm, time=%dns, settled=%d", waRes.TotalDistance, waRes.ExecutionTimeNs, waRes.SettledNodes)

	// Contraction Hierarchies
	ch := PreprocessCH(g)
	t.Logf("CH preprocessed in %v", ch.PreprocTime)
	chRes := ch.Query(start, target, true)
	if !chRes.Found {
		t.Fatalf("CH failed to find path")
	}
	t.Logf("CH: dist=%.1fm, time=%dns, settled=%d", chRes.TotalDistance, chRes.ExecutionTimeNs, chRes.SettledNodes)
}

func TestAlgorithmsGrid(t *testing.T) {
	grid := graph.NewGridGraph(50, 50, 50.1, 8.6, 10.0)
	grid.GenerateObstacles(0.2)

	start := graph.GridPoint{X: 2, Y: 2}
	target := graph.GridPoint{X: 47, Y: 47}
	grid.SetBlocked(start.X, start.Y, false)
	grid.SetBlocked(target.X, target.Y, false)

	// Grid Dijkstra
	dRes := GridAStar(grid, start, target, 0, true)
	t.Logf("Grid Dijkstra: dist=%.1fm, time=%dns, settled=%d", dRes.TotalDistance, dRes.ExecutionTimeNs, dRes.SettledNodes)

	// Grid A*
	aRes := GridAStar(grid, start, target, 1.0, true)
	t.Logf("Grid A*: dist=%.1fm, time=%dns, settled=%d", aRes.TotalDistance, aRes.ExecutionTimeNs, aRes.SettledNodes)

	// JPS
	jpsRes := JPS(grid, start, target, true)
	if !jpsRes.Found {
		t.Fatalf("JPS failed to find path")
	}
	t.Logf("JPS: dist=%.1fm, time=%dns, settled=%d", jpsRes.TotalDistance, jpsRes.ExecutionTimeNs, jpsRes.SettledNodes)
}
