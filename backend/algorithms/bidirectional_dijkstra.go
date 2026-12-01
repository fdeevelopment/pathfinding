package algorithms

import (
	"math"
	"runtime"
	"time"

	"pathfinding-backend/graph"
)

// ============================================================================
// BIDIREKTIONALER DIJKSTRA (Suche von zwei Seiten gleichzeitig!)
// ============================================================================
// Grundidee: Stell dir zwei Freunde vor, die sich treffen wollen. Statt dass
// einer die ganze Stadt allein absucht (ein riesiger Suchkreis), laufen BEIDE
// gleichzeitig los:
// - Suche F (Forward) startet am Start und läuft vorwärts.
// - Suche B (Backward) startet am Ziel und läuft rückwärts (gegen Einbahnstraßen!).
//
// Warum ist das schneller?
// Ein großer Kreis mit Radius R hat die Fläche pi * R^2.
// Zwei halb so große Kreise (Radius R/2) haben zusammen nur die HALBE Fläche!
// Dadurch müssen nur etwa halb so viele Kreuzungen geprüft werden – und der
// Weg ist trotzdem GARANTIERT optimal.
// ============================================================================

// BidirectionalDijkstra führt eine symmetrische Zwei-Wege-Dijkstra-Suche aus.
func BidirectionalDijkstra(g *graph.Graph, start, target graph.NodeID, recordTimelapse bool) *PathResult {
	var mStart runtime.MemStats
	runtime.ReadMemStats(&mStart)
	startTime := time.Now()

	// Weil zwei Suchen gleichzeitig laufen, brauchen wir alle Listen DOPPELT:
	// einmal mit "F" (Forward = vorwärts vom Start) und einmal mit "B" (Backward = rückwärts vom Ziel).
	n := len(g.Nodes)
	distF := make([]float64, n)      // Abstand vom Start
	distB := make([]float64, n)      // Abstand vom Ziel (rückwärts gemessen)
	prevF := make([]graph.NodeID, n) // Vorgänger auf dem Weg vom Start
	prevB := make([]graph.NodeID, n) // Nachfolger auf dem Weg Richtung Ziel
	visitedF := make([]bool, n)      // Von der Vorwärtssuche schon abgehakt?
	visitedB := make([]bool, n)      // Von der Rückwärtssuche schon abgehakt?

	for i := 0; i < n; i++ {
		distF[i] = math.Inf(1)
		distB[i] = math.Inf(1)
		prevF[i] = graph.NoNode
		prevB[i] = graph.NoNode
	}

	distF[start] = 0
	distB[target] = 0

	// Zwei getrennte To-Do-Listen: eine für die Vorwärtssuche, eine für die Rückwärtssuche.
	pqF := NewIndexedPriorityQueue(n)
	pqB := NewIndexedPriorityQueue(n)
	pqF.Push(start, 0)
	pqB.Push(target, 0)

	settledCount := 0
	relaxedCount := 0
	var timelapse []StepEvent

	if recordTimelapse {
		startNode := g.Nodes[start]
		timelapse = append(timelapse, StepEvent{
			Step:   0,
			NodeID: start,
			Lat:    startNode.Lat,
			Lon:    startNode.Lon,
			Type:   "frontier_forward",
			Dist:   0,
		})
		targetNode := g.Nodes[target]
		timelapse = append(timelapse, StepEvent{
			Step:   0,
			NodeID: target,
			Lat:    targetNode.Lat,
			Lon:    targetNode.Lon,
			Type:   "frontier_backward",
			Dist:   0,
		})
	}

	// Hier merken wir uns den bisher kürzesten Treffpunkt der beiden Suchwellen!
	// Wichtig: Der allererste Treffpunkt ist nicht unbedingt schon der kürzeste Weg.
	bestDist := math.Inf(1)
	meetingFrom := graph.NoNode // Letzte Kreuzung der Vorwärtssuche am Treffpunkt
	meetingTo := graph.NoNode   // Erste Kreuzung der Rückwärtssuche am Treffpunkt
	found := false

	// Sonderfall: Start und Ziel sind genau derselbe Punkt.
	if start == target {
		found = true
		bestDist = 0
		meetingFrom = start
		meetingTo = start
	} else {
		// Hauptschleife: Läuft, solange beide Suchen noch Kreuzungen zu prüfen haben.
		for pqF.Len() > 0 && pqB.Len() > 0 {
			_, minF := pqF.Peek() // Kleinste noch offene Distanz der Vorwärtssuche
			_, minB := pqB.Peek() // Kleinste noch offene Distanz der Rückwärtssuche

			// Abbruchbedingung (Beweis für Optimalität):
			// Wenn selbst die beiden kürzesten noch offenen Wege zusammen schon mindestens
			// so lang sind wie unser bester Treffer (bestDist), kann kein besserer Weg mehr kommen!
			if minF+minB >= bestDist {
				found = true
				break
			}

			// Wir machen immer dort einen Schritt weiter, wo der kleinere Suchkreis ist.
			// So wachsen beide Wellen schön gleichmäßig aufeinander zu.
			if minF <= minB {
				// --- SCHRITT DER VORWÄRTSSUCHE (vom Start) ---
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

				// Hat die Rückwärtssuche diese Kreuzung u auch schon erreicht?
				// Wenn ja, haben sich die beiden Suchen hier getroffen!
				if distB[u] < math.Inf(1) {
					if distF[u]+distB[u] < bestDist {
						bestDist = distF[u] + distB[u]
						meetingFrom = u
						meetingTo = u
					}
				}

				// Alle ausgehenden Straßen von u prüfen (normal vorwärts fahren).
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

						if pqF.Contains(v) {
							pqF.DecreaseKey(v, newDist)
						} else {
							pqF.Push(v, newDist)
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

					// Prüfen, ob wir über diese Straße (u -> v) direkt an die Rückwärtssuche andocken können.
					if distB[v] < math.Inf(1) {
						if distF[u]+edge.Weight+distB[v] < bestDist {
							bestDist = distF[u] + edge.Weight + distB[v]
							meetingFrom = u
							meetingTo = v
						}
					}
				}
			} else {
				// --- SCHRITT DER RÜCKWÄRTSSUCHE (vom Ziel) ---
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

				// Hat die Vorwärtssuche diese Kreuzung u schon erreicht? -> Treffpunkt prüfen!
				if distF[u] < math.Inf(1) {
					if distF[u]+distB[u] < bestDist {
						bestDist = distF[u] + distB[u]
						meetingFrom = u
						meetingTo = u
					}
				}

				// Wichtig bei Einbahnstraßen: Rückwärts dürfen wir nur Straßen zurückgehen,
				// die auch wirklich IN Richtung u hineinführen (g.InEdges[u]).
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

						if pqB.Contains(v) {
							pqB.DecreaseKey(v, newDist)
						} else {
							pqB.Push(v, newDist)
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

					// Prüfen, ob sich Vorwärts- und Rückwärtssuche über die Straße (v -> u) verbinden.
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
		Algorithm:        "Bidirektionaler Dijkstra",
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

	// Jetzt kleben wir die beiden Hälften des Weges am Treffpunkt zusammen:
	// Hälfte 1: Start -> ... -> meetingFrom
	// Hälfte 2: meetingTo -> ... -> Ziel
	if found && meetingFrom != graph.NoNode && meetingTo != graph.NoNode {
		result.TotalDistance = bestDist

		// Teil 1: Vom Treffpunkt rückwärts bis zum Start laufen.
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

		// Teil 1 umdrehen, damit er richtig herum läuft: Start -> ... -> meetingFrom.
		fwdPath := make([]graph.NodeID, len(fwdRev))
		for i := range fwdRev {
			fwdPath[i] = fwdRev[len(fwdRev)-1-i]
		}

		// Falls das Treffen über eine Verbindungsstraße (meetingFrom -> meetingTo) passierte,
		// hängen wir meetingTo als Brücke dazwischen.
		if meetingFrom != meetingTo {
			fwdPath = append(fwdPath, meetingTo)
		}

		// Teil 2: Vom Treffpunkt einfach den Schildern der Rückwärtssuche bis zum Ziel folgen.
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

		// Eventuelle doppelte Einträge direkt nebeneinander entfernen.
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
