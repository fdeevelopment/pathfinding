package algorithms

import (
	"math"
	"runtime"
	"time"

	"pathfinding-backend/graph"
)

// ============================================================================
// BIDIREKTIONALER A* (Zwei Suchtrupps – und BEIDE haben einen Kompass!)
// ============================================================================
// Grundidee: Kombiniert die beiden Tricks von "Bidirektionaler Dijkstra" und "A*":
// - Suche F läuft vom Start mit Kompass in Richtung Ziel.
// - Suche B läuft vom Ziel rückwärts mit Kompass in Richtung Start.
//
// Dadurch entstehen zwei schmale Suchkegel, die direkt aufeinander zusteuern
// und sich in der Mitte treffen. Das spart noch einmal deutlich mehr Rechenschritte
// als normaler A* oder Bidirektionaler Dijkstra allein.
// ============================================================================

// BidirectionalAStar führt die bidirektionale A*-Suche auf dem Straßennetz aus.
func BidirectionalAStar(g *graph.Graph, start, target graph.NodeID, recordTimelapse bool) *PathResult {
	var mStart runtime.MemStats
	runtime.ReadMemStats(&mStart)
	startTime := time.Now()

	// Wieder doppelte Buchführung: F = Vorwärts (vom Start), B = Rückwärts (vom Ziel).
	n := len(g.Nodes)
	distF := make([]float64, n)      // Bisherige echte Kosten vom Start
	distB := make([]float64, n)      // Bisherige echte Kosten vom Ziel (rückwärts)
	prevF := make([]graph.NodeID, n) // Vorgänger-Kette vom Start
	prevB := make([]graph.NodeID, n) // Vorgänger-Kette vom Ziel
	visitedF := make([]bool, n)      // Vorwärts schon abgehakt?
	visitedB := make([]bool, n)      // Rückwärts schon abgehakt?

	for i := 0; i < n; i++ {
		distF[i] = math.Inf(1)
		distB[i] = math.Inf(1)
		prevF[i] = graph.NoNode
		prevB[i] = graph.NoNode
	}

	distF[start] = 0
	distB[target] = 0

	startNode := g.Nodes[start]
	targetNode := g.Nodes[target]

	maxSpeedMs := g.MaxSpeedKmh / 3.6
	if maxSpeedMs <= 0 {
		maxSpeedMs = 120.0 / 3.6
	}

	// Kompass für die Vorwärtssuche: Schätzt den Restweg zum ZIEL.
	hF := func(id graph.NodeID) float64 {
		nd := g.Nodes[id]
		hDist := graph.Haversine(nd.Lat, nd.Lon, targetNode.Lat, targetNode.Lon)
		if g.CostMetric == "distance" {
			return hDist
		}
		return hDist / maxSpeedMs
	}

	// Kompass für die Rückwärtssuche: Schätzt den Restweg zum START.
	hB := func(id graph.NodeID) float64 {
		nd := g.Nodes[id]
		hDist := graph.Haversine(nd.Lat, nd.Lon, startNode.Lat, startNode.Lon)
		if g.CostMetric == "distance" {
			return hDist
		}
		return hDist / maxSpeedMs
	}

	// Beide To-Do-Listen starten mit ihrer jeweiligen Luftlinien-Schätzung.
	pqF := NewIndexedPriorityQueue(n)
	pqB := NewIndexedPriorityQueue(n)
	pqF.Push(start, hF(start))
	pqB.Push(target, hB(target))

	settledCount := 0
	relaxedCount := 0
	var timelapse []StepEvent

	if recordTimelapse {
		timelapse = append(timelapse, StepEvent{
			Step:   0,
			NodeID: start,
			Lat:    startNode.Lat,
			Lon:    startNode.Lon,
			Type:   "frontier_forward",
			Dist:   0,
		})
		timelapse = append(timelapse, StepEvent{
			Step:   0,
			NodeID: target,
			Lat:    targetNode.Lat,
			Lon:    targetNode.Lon,
			Type:   "frontier_backward",
			Dist:   0,
		})
	}

	// Merkt sich die beste Verbindung, bei der sich beide Suchtrupps bisher begegnet sind.
	bestDist := math.Inf(1)
	meetingFrom := graph.NoNode
	meetingTo := graph.NoNode
	found := false

	if start == target {
		found = true
		bestDist = 0
		meetingFrom = start
		meetingTo = start
	} else {
		for pqF.Len() > 0 && pqB.Len() > 0 {
			_, minF := pqF.Peek() // Beste geschätzte Gesamtlänge in der Vorwärtssuche
			_, minB := pqB.Peek() // Beste geschätzte Gesamtlänge in der Rückwärtssuche

			// Abbruchbedingung für Bidirektionales A*:
			// Erst wenn BEIDE To-Do-Listen keinen Weg mehr versprechen, der kürzer als
			// unser bester Treffer (bestDist) ist, sind wir sicher, den kürzesten Weg zu haben!
			if minF >= bestDist && minB >= bestDist {
				found = true
				break
			}

			// Immer die Seite voranschreiten lassen, deren beste Schätzung kleiner ist.
			if minF <= minB {
				// --- VORWÄRTSSCHRITT (mit Ziel-Kompass hF) ---
				u, _ := pqF.Pop()
				if visitedF[u] {
					continue
				}
				visitedF[u] = true
				settledCount++

				if recordTimelapse && (n <= 1500 || settledCount%(n/1000) == 0 || u == target) {
					uNode := g.Nodes[u]
					timelapse = append(timelapse, StepEvent{
						Step:   settledCount,
						NodeID: u,
						Lat:    uNode.Lat,
						Lon:    uNode.Lon,
						Type:   "settled_forward",
						Dist:   distF[u],
					})
				}

				// Prüfen, ob die Rückwärtssuche u auch schon kennt -> möglicher Treffpunkt!
				if distB[u] < math.Inf(1) {
					if distF[u]+distB[u] < bestDist {
						bestDist = distF[u] + distB[u]
						meetingFrom = u
						meetingTo = u
					}
				}

				for _, edge := range g.OutEdges[u] {
					relaxedCount++
					v := edge.To
					if visitedF[v] {
						continue
					}

					newDist := distF[u] + edge.Weight
					if newDist < distF[v] {
						distF[v] = newDist
						prevF[v] = u
						// Priorität = echte Strecke vom Start + Luftlinie zum Ziel
						priority := newDist + hF(v)

						if pqF.Contains(v) {
							pqF.DecreaseKey(v, priority)
						} else {
							pqF.Push(v, priority)
							if recordTimelapse && (n <= 1500 || relaxedCount%(n/1000) == 0) {
								vNode := g.Nodes[v]
								timelapse = append(timelapse, StepEvent{
									Step:   settledCount,
									NodeID: v,
									Lat:    vNode.Lat,
									Lon:    vNode.Lon,
									Type:   "frontier_forward",
									Dist:   newDist,
								})
							}
						}
					}

					// Prüfen, ob die Kante (u -> v) direkt mit der Rückwärtssuche verbindet.
					if distB[v] < math.Inf(1) {
						if distF[u]+edge.Weight+distB[v] < bestDist {
							bestDist = distF[u] + edge.Weight + distB[v]
							meetingFrom = u
							meetingTo = v
						}
					}
				}
			} else {
				// --- RÜCKWÄRTSSCHRITT (mit Start-Kompass hB) ---
				u, _ := pqB.Pop()
				if visitedB[u] {
					continue
				}
				visitedB[u] = true
				settledCount++

				if recordTimelapse && (n <= 1500 || settledCount%(n/1000) == 0 || u == start) {
					uNode := g.Nodes[u]
					timelapse = append(timelapse, StepEvent{
						Step:   settledCount,
						NodeID: u,
						Lat:    uNode.Lat,
						Lon:    uNode.Lon,
						Type:   "settled_backward",
						Dist:   distB[u],
					})
				}

				// Treffpunkt mit der Vorwärtssuche prüfen.
				if distF[u] < math.Inf(1) {
					if distF[u]+distB[u] < bestDist {
						bestDist = distF[u] + distB[u]
						meetingFrom = u
						meetingTo = u
					}
				}

				// Rückwärts entlang der eingehenden Straßen (InEdges) laufen.
				for _, edge := range g.InEdges[u] {
					relaxedCount++
					v := edge.From
					if visitedB[v] {
						continue
					}

					newDist := distB[u] + edge.Weight
					if newDist < distB[v] {
						distB[v] = newDist
						prevB[v] = u
						// Priorität = echte Strecke vom Ziel + Luftlinie zum Start
						priority := newDist + hB(v)

						if pqB.Contains(v) {
							pqB.DecreaseKey(v, priority)
						} else {
							pqB.Push(v, priority)
							if recordTimelapse && (n <= 1500 || relaxedCount%(n/1000) == 0) {
								vNode := g.Nodes[v]
								timelapse = append(timelapse, StepEvent{
									Step:   settledCount,
									NodeID: v,
									Lat:    vNode.Lat,
									Lon:    vNode.Lon,
									Type:   "frontier_backward",
									Dist:   newDist,
								})
							}
						}
					}

					// Verbindung zur Vorwärtssuche über die Kante (v -> u) prüfen.
					if distF[v] < math.Inf(1) {
						if distF[v]+edge.Weight+distB[u] < bestDist {
							bestDist = distF[v] + edge.Weight + distB[u]
							meetingFrom = v
							meetingTo = u
						}
					}
				}
			}
		}
	}

	if bestDist < math.Inf(1) {
		found = true
	}

	duration := time.Since(startTime)
	var mEnd runtime.MemStats
	runtime.ReadMemStats(&mEnd)

	result := &PathResult{
		Algorithm:        "Bidirektionaler A*",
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

	// Beide Weghälften am Treffpunkt (meetingFrom -> meetingTo) zusammenfügen.
	if found && meetingFrom != graph.NoNode && meetingTo != graph.NoNode {
		result.TotalDistance = bestDist

		// Hälfte 1: Vom Treffpunkt rückwärts zum Start einsammeln...
		var fwdRev []graph.NodeID
		curr := meetingFrom
		visitedFwd := make(map[graph.NodeID]bool)
		for curr != start && curr != graph.NoNode {
			fwdRev = append(fwdRev, curr)
			visitedFwd[curr] = true
			p := prevF[curr]
			if visitedFwd[p] || p == graph.NoNode {
				break
			}
			curr = p
		}
		if curr == start {
			fwdRev = append(fwdRev, start)
		}

		// ...und umdrehen (Start -> ... -> meetingFrom).
		fwdPath := make([]graph.NodeID, len(fwdRev))
		for i := range fwdRev {
			fwdPath[i] = fwdRev[len(fwdRev)-1-i]
		}

		// Falls das Treffen über eine Straße dazwischen stattfand, meetingTo anhängen.
		if meetingFrom != meetingTo {
			fwdPath = append(fwdPath, meetingTo)
		}

		// Hälfte 2: Von meetingTo direkt weiter bis zum Ziel.
		curr = meetingTo
		visitedBwd := make(map[graph.NodeID]bool)
		for curr != target && curr != graph.NoNode {
			visitedBwd[curr] = true
			p := prevB[curr]
			if visitedBwd[p] || p == graph.NoNode {
				break
			}
			fwdPath = append(fwdPath, p)
			curr = p
		}

		// Doppelte aufeinanderfolgende Kreuzungen entfernen.
		cleanedPath := make([]graph.NodeID, 0, len(fwdPath))
		for _, id := range fwdPath {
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
		} else if start == target && len(cleanedPath) == 1 && cleanedPath[0] == start {
			result.Path = cleanedPath
			coords := [][2]float64{{g.Nodes[start].Lat, g.Nodes[start].Lon}}
			result.Coordinates = coords
		} else {
			result.Found = false
			result.Path = nil
			result.Coordinates = nil
		}
	} else {
		result.Found = false
	}

	return result
}
