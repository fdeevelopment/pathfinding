package algorithms

import (
	"math"
	"runtime"
	"time"

	"pathfinding-backend/graph"
)

// ============================================================================
// WEIGHTED A* ("Ungeduldiger A*" – Hauptsache schnell ans Ziel!)
// ============================================================================
// Grundidee: Funktioniert fast genau wie Standard A*, aber wir drehen den
// Einfluss des Kompasses (Heuristik h) mit einem Gewichtsfaktor w > 1 auf:
//
//     f(x) = g(x) + w * h(x)     (z. B. w = 2,5)
//
// Was passiert dadurch?
// Der Algorithmus ignoriert Umwege und stürmt wie ein Laserstrahl direkt auf
// das Ziel zu. Dadurch prüft er viel weniger Kreuzungen und ist extrem schnell!
//
// Der Haken ("Bounded Suboptimality"):
// Weil er so ungeduldig ist, übersieht er manchmal eine etwas kürzere Route.
// Er findet also nicht garantiert den allerbesten Weg – aber der gefundene Weg
// ist mathematisch garantiert höchstens w-mal so lang wie das Optimum.
// Ideal für Computerspiele oder Roboter, bei denen Geschwindigkeit zählt!
// ============================================================================

// WeightedAStar führt den gewichteten A*-Algorithmus mit Faktor "weight" (w) aus.
func WeightedAStar(g *graph.Graph, start, target graph.NodeID, weight float64, recordTimelapse bool) *PathResult {
	// Wenn kein sinnvolles Gewicht > 1 angegeben wurde, nehmen wir 2.5 als Standardwert.
	if weight <= 1.0 {
		weight = 2.5
	}

	var mStart runtime.MemStats
	runtime.ReadMemStats(&mStart)
	startTime := time.Now()

	n := len(g.Nodes)
	targetNode := g.Nodes[target]

	gScore := make([]float64, n)    // Echte bisherige Kosten vom Start
	fScore := make([]float64, n)    // Gewichtete Priorität: g(x) + w * h(x)
	prev := make([]graph.NodeID, n) // Vorgänger für die Weg-Rekonstruktion
	visited := make([]bool, n)      // Schon endgültig abgehakt?

	for i := range gScore {
		gScore[i] = math.Inf(1)
		fScore[i] = math.Inf(1)
		prev[i] = graph.NoNode
	}

	startNode := g.Nodes[start]
	maxSpeedMs := g.MaxSpeedKmh / 3.6
	if maxSpeedMs <= 0 {
		maxSpeedMs = 120.0 / 3.6
	}

	// Kompass (Luftlinie per Haversine-Formel) – genau wie beim normalen A*.
	heuristic := func(lat, lon float64) float64 {
		hDist := graph.Haversine(lat, lon, targetNode.Lat, targetNode.Lon)
		if g.CostMetric == "distance" {
			return hDist
		}
		return hDist / maxSpeedMs
	}

	// Startpunkt eintragen – hier bereits mit Faktor "weight" multipliziert!
	hStart := heuristic(startNode.Lat, startNode.Lon)
	gScore[start] = 0
	fScore[start] = weight * hStart

	pq := NewIndexedPriorityQueue(n)
	pq.Push(start, fScore[start])

	settledCount := 0
	relaxedCount := 0
	var timelapse []StepEvent

	if recordTimelapse {
		timelapse = append(timelapse, StepEvent{
			Step:   0,
			NodeID: start,
			Lat:    startNode.Lat,
			Lon:    startNode.Lon,
			Type:   "frontier",
			Dist:   0,
		})
	}

	found := false

	// Hauptschleife: Durch das große Gewicht w werden fast nur Kreuzungen gewählt,
	// die ganz nah an der Luftlinie zum Ziel liegen.
	for pq.Len() > 0 {
		u, _ := pq.Pop()
		if visited[u] {
			continue
		}
		visited[u] = true
		settledCount++

		uNode := g.Nodes[u]
		if recordTimelapse && (n <= 1500 || settledCount%(n/1000) == 0 || u == target) {
			timelapse = append(timelapse, StepEvent{
				Step:   settledCount,
				NodeID: u,
				Lat:    uNode.Lat,
				Lon:    uNode.Lon,
				Type:   "settled",
				Dist:   gScore[u],
			})
		}

		// Ziel erreicht -> sofort abbrechen!
		if u == target {
			found = true
			break
		}

		// Alle ausgehenden Straßen von u prüfen.
		for _, edge := range g.OutEdges[u] {
			relaxedCount++
			v := edge.To
			if visited[v] {
				continue
			}

			tentativeG := gScore[u] + edge.Weight
			if tentativeG < gScore[v] {
				prev[v] = u
				gScore[v] = tentativeG
				vNode := g.Nodes[v]
				h := heuristic(vNode.Lat, vNode.Lon)
				// DER ENTSCHEIDENDE UNTERSCHIED ZU STANDARD A*:
				// Die geschätzte Reststrecke h zählt w-fach so stark!
				fScore[v] = tentativeG + weight*h

				if pq.Contains(v) {
					pq.DecreaseKey(v, fScore[v])
				} else {
					pq.Push(v, fScore[v])
					if recordTimelapse && (n <= 1500 || relaxedCount%(n/1000) == 0) {
						timelapse = append(timelapse, StepEvent{
							Step:   settledCount,
							NodeID: v,
							Lat:    vNode.Lat,
							Lon:    vNode.Lon,
							Type:   "frontier",
							Dist:   gScore[v],
						})
					}
				}
			}
		}
	}

	duration := time.Since(startTime)
	var mEnd runtime.MemStats
	runtime.ReadMemStats(&mEnd)

	result := &PathResult{
		Algorithm:        "Weighted A*",
		Found:            found,
		ExecutionTimeNs:  duration.Nanoseconds(),
		ExecutionTimeMs:  float64(duration.Nanoseconds()) / 1e6,
		SettledNodes:     settledCount,
		RelaxedEdges:     relaxedCount,
		Optimal:          false, // Garantiert NICHT immer den absolut kürzesten Weg!
		OptimalityRatio:  1.0,   // Wird später im Benchmark mit dem echten Optimum verglichen
		MemoryAllocBytes: mEnd.TotalAlloc - mStart.TotalAlloc,
		TimelapseEvents:  timelapse,
	}

	// Gefundenen Weg vom Ziel rückwärts zum Start zusammensetzen und umdrehen.
	if found {
		curr := target
		var revPath []graph.NodeID
		visitedPath := make(map[graph.NodeID]bool)

		for curr != start && curr != graph.NoNode {
			revPath = append(revPath, curr)
			visitedPath[curr] = true
			p := prev[curr]
			if visitedPath[p] || p == graph.NoNode {
				break
			}
			curr = p
		}
		if curr == start {
			revPath = append(revPath, start)
		}

		// Reihenfolge umdrehen: Start -> Ziel
		nPath := len(revPath)
		path := make([]graph.NodeID, nPath)
		for i := 0; i < nPath; i++ {
			path[i] = revPath[nPath-1-i]
		}

		// Doppelte aufeinanderfolgende Knoten entfernen.
		cleanedPath := make([]graph.NodeID, 0, len(path))
		for _, id := range path {
			if len(cleanedPath) == 0 || cleanedPath[len(cleanedPath)-1] != id {
				cleanedPath = append(cleanedPath, id)
			}
		}

		if len(cleanedPath) >= 2 && cleanedPath[0] == start && cleanedPath[len(cleanedPath)-1] == target {
			result.Path = cleanedPath
			totalDist, totalTime, avgSpeed, streets := g.ComputePathMetrics(cleanedPath)
			result.TotalDistance = totalDist
			result.TravelTimeS = totalTime
			result.AvgSpeedKmh = avgSpeed
			result.CostMetric = g.CostMetric
			result.StreetNames = streets

			coords := make([][2]float64, len(cleanedPath))
			for i, id := range cleanedPath {
				node := g.Nodes[id]
				coords[i] = [2]float64{node.Lat, node.Lon}
			}
			result.Coordinates = coords
		} else {
			result.Found = false
			result.Path = nil
			result.Coordinates = nil
		}
	}

	return result
}
