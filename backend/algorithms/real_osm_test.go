package algorithms

import (
	"testing"

	"pathfinding-backend/graph"
)

func TestRealOSMPathfinding(t *testing.T) {
	g, err := graph.LoadRealOSMGraph("../data/leer_real_osm.json")
	if err != nil {
		t.Fatalf("Failed to load real OSM graph for Leer: %v", err)
	}

	t.Logf("Loaded real OSM graph (Leer, Ostfriesland): %d nodes, %d edges", g.NodeCount(), g.EdgeCount())
	if g.NodeCount() < 5000 {
		t.Fatalf("Expected at least 5000 nodes for Leer, got %d", g.NodeCount())
	}

	// Pick two real nodes across Leer (Ostfriesland):
	// E.g. Bahnhof Leer to Schloss Evenburg in Loga
	start, _ := g.FindNearestNode(53.2314, 7.4642) // near Bahnhof Leer
	target, _ := g.FindNearestNode(53.2287, 7.4770) // near Schloss Evenburg / Loga

	t.Logf("Start Node: %d (Lat=%.5f, Lon=%.5f), Target Node: %d (Lat=%.5f, Lon=%.5f)",
		start, g.Nodes[start].Lat, g.Nodes[start].Lon,
		target, g.Nodes[target].Lat, g.Nodes[target].Lon)

	// 1. Dijkstra on real streets
	dRes := Dijkstra(g, start, target, true)
	if !dRes.Found {
		t.Fatalf("Dijkstra failed on real streets")
	}
	t.Logf("Dijkstra: dist=%.1fm, time=%dns, settled=%d, streets=%v",
		dRes.TotalDistance, dRes.ExecutionTimeNs, dRes.SettledNodes, dRes.StreetNames)

	// 2. Standard A* on real streets
	aRes := AStar(g, start, target, true)
	if !aRes.Found {
		t.Fatalf("A* failed on real streets")
	}
	t.Logf("A*: dist=%.1fm, time=%dns, settled=%d, streets=%v",
		aRes.TotalDistance, aRes.ExecutionTimeNs, aRes.SettledNodes, aRes.StreetNames)

	// Verify exact optimal distance
	if dRes.TotalDistance != aRes.TotalDistance {
		t.Errorf("Dijkstra (%.2f) and A* (%.2f) distance mismatch!", dRes.TotalDistance, aRes.TotalDistance)
	}

	// 3. Weighted A* on real streets
	waRes := WeightedAStar(g, start, target, 2.5, true)
	if !waRes.Found {
		t.Fatalf("Weighted A* failed on real streets")
	}
	t.Logf("Weighted A*: dist=%.1fm, time=%dns, settled=%d, streets=%v",
		waRes.TotalDistance, waRes.ExecutionTimeNs, waRes.SettledNodes, waRes.StreetNames)

	// 4. Contraction Hierarchies on real streets
	ch := PreprocessCH(g)
	t.Logf("CH preprocessed real OSM graph in %v", ch.PreprocTime)
	chRes := ch.Query(start, target, true)
	if !chRes.Found {
		t.Fatalf("CH failed on real streets")
	}
	t.Logf("CH: dist=%.1fm, time=%dns, settled=%d, streets=%v",
		chRes.TotalDistance, chRes.ExecutionTimeNs, chRes.SettledNodes, chRes.StreetNames)

	// Verify CH path continuity: every adjacent pair in chRes.Path must be a direct edge in g
	for i := 0; i < len(chRes.Path)-1; i++ {
		u := chRes.Path[i]
		v := chRes.Path[i+1]
		hasEdge := false
		for _, e := range g.OutEdges[u] {
			if e.To == v {
				hasEdge = true
				break
			}
		}
		if !hasEdge {
			t.Fatalf("CH path has disconnected or reversed step between %d and %d at index %d!", u, v, i)
		}
	}
	t.Logf("CH path verified: all %d steps strictly continuous on real road network!", len(chRes.Path))
}
