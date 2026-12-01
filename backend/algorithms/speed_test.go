package algorithms

import (
	"math"
	"testing"

	"pathfinding-backend/graph"
)

func TestTravelTimeVsDistanceRouting(t *testing.T) {
	g, err := graph.LoadRealOSMGraph("../data/leer_real_osm.json")
	if err != nil {
		t.Fatalf("Failed to load real OSM graph for Leer: %v", err)
	}

	testCases := []struct {
		name     string
		startLat float64
		startLon float64
		destLat  float64
		destLon  float64
	}{
		{"Bahnhof -> Schloss Evenburg", 53.2314, 7.4642, 53.2287, 7.4770},
		{"Altstadt -> Klinikum", 53.2296, 7.4536, 53.2339, 7.4596},
		{"Zentrum -> Heisfelde", 53.2314, 7.4642, 53.2620, 7.4600},
		{"Leerort -> Logabirum", 53.2100, 7.4350, 53.2450, 7.5050},
		{"Autobahnkreuz A31/A28", 53.2200, 7.4400, 53.2680, 7.4800},
	}

	for _, tc := range testCases {
		start, _ := g.FindNearestNode(tc.startLat, tc.startLon)
		target, _ := g.FindNearestNode(tc.destLat, tc.destLon)

		// 1. Distance-Optimized
		for u := range g.OutEdges {
			for i := range g.OutEdges[u] {
				g.OutEdges[u][i].Weight = g.OutEdges[u][i].Distance
			}
		}
		for u := range g.InEdges {
			for i := range g.InEdges[u] {
				g.InEdges[u][i].Weight = g.InEdges[u][i].Distance
			}
		}
		resDist := Dijkstra(g, start, target, false)

		// 2. Time-Optimized (Speed factored in!)
		for u := range g.OutEdges {
			for i := range g.OutEdges[u] {
				g.OutEdges[u][i].Weight = g.OutEdges[u][i].TravelTimeS
			}
		}
		for u := range g.InEdges {
			for i := range g.InEdges[u] {
				g.InEdges[u][i].Weight = g.InEdges[u][i].TravelTimeS
			}
		}
		resTime := Dijkstra(g, start, target, false)

		t.Logf("=== %s ===", tc.name)
		t.Logf("  [Kürzeste Distanz]: dist=%.1fm, time=%.1fs (%.2f min), streets=%v",
			resDist.TotalDistance, resDist.TravelTimeS, resDist.TravelTimeS/60.0, resDist.StreetNames)
		t.Logf("  [Schnellste Route]: dist=%.1fm, time=%.1fs (%.2f min), avg_speed=%.1f km/h, streets=%v",
			resTime.TotalDistance, resTime.TravelTimeS, resTime.TravelTimeS/60.0, resTime.AvgSpeedKmh, resTime.StreetNames)

		if math.Abs(resTime.TotalDistance) < 1e-4 {
			t.Fatalf("Distance cannot be zero")
		}
	}
}
