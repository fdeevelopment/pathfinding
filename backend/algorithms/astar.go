package algorithms

import (
	"math"
	"runtime"
	"time"

	"pathfinding-backend/graph"
)

// ============================================================================
// STANDARD A*-ALGORITHMUS ("A-Stern" – Dijkstra mit Kompass!)
// ============================================================================
// Grundidee: Dijkstra sucht blind in alle Richtungen. A* ist schlauer:
// Er weiß, wo das Ziel auf der Karte liegt, und schätzt mit der Luftlinie
// (Heuristik h), wie weit es von jeder Kreuzung ungefähr noch bis zum Ziel ist.
//
// Die Zauberformel von A* lautet:
//     f(x) = g(x) + h(x)
// - g(x): Wie weit sind wir vom Start bis x SCHON gefahren? (echter Wert)
// - h(x): Wie weit ist es von x bis zum Ziel MINDESTENS noch? (Luftlinien-Schätzung)
// - f(x): Geschätzte Gesamtstrecke über x.
//
// Weil A* immer die Kreuzung mit dem kleinsten f(x) wählt, bewegt sich die
// Suchwelle wie ein Pfeil direkt auf das Ziel zu – und findet trotzdem
// GARANTIERT den optimalen Weg (solange h(x) die echte Strecke nie überschätzt).
// ============================================================================

// AStar führt den Standard-A*-Algorithmus auf dem Straßennetz g aus.
func AStar(g *graph.Graph, start, target graph.NodeID, recordTimelapse bool) *PathResult {
	var mStart runtime.MemStats
	runtime.ReadMemStats(&mStart)
	startTime := time.Now()

	n := len(g.Nodes)
	targetNode := g.Nodes[target]

	gScore := make([]float64, n)    // gScore[x] = echte bisherige Kosten vom Start bis x
	fScore := make([]float64, n)    // fScore[x] = gScore[x] + geschätzter Restweg zum Ziel
	prev := make([]graph.NodeID, n) // Vorgänger zum späteren Zurückverfolgen des Wegs
	visited := make([]bool, n)      // Schon endgültig geprüft?

	for i := range gScore {
		gScore[i] = math.Inf(1)
		fScore[i] = math.Inf(1)
		prev[i] = graph.NoNode
	}

	// Höchstgeschwindigkeit auf der Karte in Meter pro Sekunde (km/h geteilt durch 3,6).
	// Brauchen wir, damit unsere Zeitschätzung im Modus "Fahrzeit" immer optimistisch bleibt.
	startNode := g.Nodes[start]
	maxSpeedMs := g.MaxSpeedKmh / 3.6
	if maxSpeedMs <= 0 {
		maxSpeedMs = 120.0 / 3.6
	}

	// Der "Kompass" (Heuristik): Berechnet die Luftlinie (Haversine auf der Erdkugel) zum Ziel.
	// - Bei "distance": Luftlinie in Metern (kürzer geht's geometrisch nicht!).
	// - Bei "time": Luftlinie geteilt durch die maximale Geschwindigkeit (schneller geht's nicht!).
	heuristic := func(lat, lon float64) float64 {
		hDist := graph.Haversine(lat, lon, targetNode.Lat, targetNode.Lon)
		if g.CostMetric == "distance" {
			return hDist
		}
		return hDist / maxSpeedMs
	}

	// Startpunkt eintragen: Bisherige Kosten = 0, geschätzte Gesamtkosten = reine Luftlinie.
	hStart := heuristic(startNode.Lat, startNode.Lon)
	gScore[start] = 0
	fScore[start] = hStart

	// Im Gegensatz zu Dijkstra sortiert die To-Do-Liste hier nach fScore (bisher + Schätzung)!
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

	// Hauptschleife: Immer die Kreuzung mit der besten Gesamtschätzung f(u) herausnehmen.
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

		// Ziel erreicht -> fertig!
		if u == target {
			found = true
			break
		}

		// Alle ausgehenden Straßen von u untersuchen.
		for _, edge := range g.OutEdges[u] {
			relaxedCount++
			v := edge.To
			if visited[v] {
				continue
			}

			// Echte Kosten bis Nachbar v über diese Straße berechnen.
			tentativeG := gScore[u] + edge.Weight
			if tentativeG < gScore[v] {
				// Besserer Weg nach v gefunden!
				prev[v] = u
				gScore[v] = tentativeG
				vNode := g.Nodes[v]
				h := heuristic(vNode.Lat, vNode.Lon)
				fScore[v] = tentativeG + h // Neue Priorität = echte Kosten + Luftlinie zum Ziel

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
		Algorithm:        "Standard A*",
		Found:            found,
		ExecutionTimeNs:  duration.Nanoseconds(),
		ExecutionTimeMs:  float64(duration.Nanoseconds()) / 1e6,
		SettledNodes:     settledCount,
		RelaxedEdges:     relaxedCount,
		Optimal:          true,
		OptimalityRatio:  1.0,
		MemoryAllocBytes: mEnd.TotalAlloc - mStart.TotalAlloc,
		TimelapseEvents:  timelapse,
	}

	// Weg vom Ziel über die Vorgänger-Kette (prev) rückwärts bis zum Start zusammensetzen.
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

		// Umdrehen in die richtige Reihenfolge: Start -> Ziel.
		nPath := len(revPath)
		path := make([]graph.NodeID, nPath)
		for i := 0; i < nPath; i++ {
			path[i] = revPath[nPath-1-i]
		}

		// Doppelte aufeinanderfolgende Kreuzungen entfernen.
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
