package graph_test

import (
	"testing"

	"pathfinding-backend/algorithms"
	"pathfinding-backend/graph"
)

func TestBuildDynamicWorldGraph(t *testing.T) {
	// Berlin coordinates: Brandenburger Tor to Alexanderplatz
	startLat, startLon := 52.5163, 13.3777
	targetLat, targetLon := 52.5200, 13.4050

	g, startID, targetID, streets, err := graph.BuildDynamicWorldGraph(startLat, startLon, targetLat, targetLon)
	if err != nil {
		t.Fatalf("BuildDynamicWorldGraph failed: %v", err)
	}

	if g.NodeCount() < 50 {
		t.Fatalf("Expected at least 50 nodes in world graph, got %d", g.NodeCount())
	}
	if g.EdgeCount() < 100 {
		t.Fatalf("Expected at least 100 edges in world graph, got %d", g.EdgeCount())
	}
	t.Logf("Generated world network: %d nodes, %d edges, %d streets", g.NodeCount(), g.EdgeCount(), len(streets))

	// 1. Run Dijkstra
	dRes := algorithms.Dijkstra(g, startID, targetID, true)
	if !dRes.Found {
		t.Fatalf("Dijkstra failed to find path on dynamic world graph")
	}
	t.Logf("Dijkstra: dist=%.1fm, settled=%d nodes", dRes.TotalDistance, dRes.SettledNodes)

	// Check that Dijkstra visited nodes westward of start (opposite target)
	sNode := g.Nodes[startID]
	westwardSettled := 0
	for _, ev := range dRes.TimelapseEvents {
		if ev.Type == "settled" && ev.Lon < sNode.Lon {
			westwardSettled++
		}
	}
	t.Logf("Dijkstra settled %d nodes in the opposite direction (westward of start)", westwardSettled)
	if westwardSettled == 0 {
		t.Errorf("Expected Dijkstra to explore in all directions including westward of start")
	}

	// 2. Run A*
	aRes := algorithms.AStar(g, startID, targetID, true)
	if !aRes.Found {
		t.Fatalf("A* failed to find path on dynamic world graph")
	}
	t.Logf("A*: dist=%.1fm, settled=%d nodes", aRes.TotalDistance, aRes.SettledNodes)

	if aRes.SettledNodes >= dRes.SettledNodes {
		t.Errorf("Expected A* to settle fewer nodes than Dijkstra (%d vs %d)", aRes.SettledNodes, dRes.SettledNodes)
	}

	// 3. Run Weighted A*
	waRes := algorithms.WeightedAStar(g, startID, targetID, 2.5, true)
	if !waRes.Found {
		t.Fatalf("Weighted A* failed to find path")
	}
	t.Logf("Weighted A*: dist=%.1fm, settled=%d nodes", waRes.TotalDistance, waRes.SettledNodes)

	// 4. Preprocess and Run Contraction Hierarchies
	ch := algorithms.PreprocessCH(g)
	chRes := ch.Query(startID, targetID, true)
	if !chRes.Found {
		t.Fatalf("Contraction Hierarchies failed to find path")
	}
	t.Logf("CH: dist=%.1fm, settled=%d nodes", chRes.TotalDistance, chRes.SettledNodes)
}
