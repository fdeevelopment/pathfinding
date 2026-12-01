package algorithms

import (
	"math"
	"runtime"
	"time"

	"pathfinding-backend/graph"
)

// ============================================================================
// DIJKSTRA-ALGORITHMUS (Der Klassiker von 1959)
// ============================================================================
// Grundidee: Stell dir vor, du kippst am Startpunkt einen Eimer Wasser auf die
// Straßenkarte. Das Wasser breitet sich gleichmäßig in ALLE Richtungen aus.
// Der Algorithmus prüft immer die Kreuzung, die aktuell am nächsten am Start liegt.
//
// Vorteil: Findet GARANTIERT den kürzesten (oder schnellsten) Weg.
// Nachteil: Schaut blind in alle Richtungen – auch weg vom Ziel – und braucht
// deshalb oft mehr Zeit als schlauere Algorithmen wie A*.
// ============================================================================

// Dijkstra sucht den kürzesten Weg von "start" nach "target" im Straßennetz g.
func Dijkstra(g *graph.Graph, start, target graph.NodeID, recordTimelapse bool) *PathResult {
	// Stoppuhr und Speicherzähler starten, damit wir am Ende die Geschwindigkeit messen können.
	var mStart runtime.MemStats
	runtime.ReadMemStats(&mStart)
	startTime := time.Now()

	// Vorbereitung: Listen für alle n Kreuzungen im Straßennetz anlegen.
	n := len(g.Nodes)
	dist := make([]float64, n)      // dist[x] = kürzeste bisher bekannte Strecke vom Start bis x
	prev := make([]graph.NodeID, n) // prev[x] = von welcher Kreuzung sind wir nach x gekommen? (für den Rückweg)
	visited := make([]bool, n)      // visited[x] = haben wir x schon endgültig abgehakt?

	// Am Anfang wissen wir noch von keinem Weg: Alle Entfernungen stehen auf "unendlich".
	for i := range dist {
		dist[i] = math.Inf(1)
		prev[i] = graph.NoNode
	}
	// Nur zum Startpunkt selbst ist die Entfernung 0.
	dist[start] = 0

	// To-Do-Liste (Priority Queue): Liefert uns immer die nächste, am nächsten gelegene Kreuzung.
	pq := NewIndexedPriorityQueue(n)
	pq.Push(start, 0)

	// Zähler für unsere Statistik und Liste für die Zeitraffer-Animation.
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
			Type:   "frontier",
			Dist:   0,
		})
	}

	found := false

	// Hauptschleife: Solange noch unbesuchte Kreuzungen auf der To-Do-Liste stehen...
	for pq.Len() > 0 {
		// 1. Nimm die Kreuzung u mit der aktuell kleinsten Gesamtstrecke vom Start.
		u, d := pq.Pop()
		if visited[u] {
			continue // Falls u schon abgehakt wurde, einfach überspringen.
		}
		// Ab jetzt steht der kürzeste Weg bis u felsenfest!
		visited[u] = true
		settledCount++

		// Für die Animation merken (bei sehr großen Karten nur jeden x-ten Schritt, damit es flüssig bleibt).
		uNode := g.Nodes[u]
		if recordTimelapse && (n <= 1500 || settledCount%(n/1000) == 0 || u == target) {
			timelapse = append(timelapse, StepEvent{
				Step:   settledCount,
				NodeID: u,
				Lat:    uNode.Lat,
				Lon:    uNode.Lon,
				Type:   "settled",
				Dist:   d,
			})
		}

		// 2. Ziel erreicht? Perfekt, dann können wir die Suche sofort beenden!
		if u == target {
			found = true
			break
		}

		// 3. Alle Straßen anschauen, die von Kreuzung u wegführen.
		for _, edge := range g.OutEdges[u] {
			relaxedCount++
			v := edge.To // Nachbarkreuzung am Ende dieser Straße
			if visited[v] {
				continue // Nachbar ist schon fertig -> nichts mehr zu verbessern.
			}

			// Was kostet es, wenn wir über u nach v fahren?
			newDist := dist[u] + edge.Weight
			// Ist dieser Weg kürzer als der bisher bekannte Weg nach v?
			if newDist < dist[v] {
				dist[v] = newDist // Neue Bestzeit speichern!
				prev[v] = u       // Merken: "Der beste Weg nach v kommt von u."

				// Nachbar v auf der To-Do-Liste aktualisieren oder neu eintragen.
				if pq.Contains(v) {
					pq.DecreaseKey(v, newDist)
				} else {
					pq.Push(v, newDist)
					if recordTimelapse && (n <= 1500 || relaxedCount%(n/1000) == 0) {
						vNode := g.Nodes[v]
						timelapse = append(timelapse, StepEvent{
							Step:   settledCount,
							NodeID: v,
							Lat:    vNode.Lat,
							Lon:    vNode.Lon,
							Type:   "frontier",
							Dist:   newDist,
						})
					}
				}
			}
		}
	}

	// Stoppuhr anhalten und Speicherverbrauch messen.
	duration := time.Since(startTime)
	var mEnd runtime.MemStats
	runtime.ReadMemStats(&mEnd)

	// Ergebnis-Paket schnüren.
	result := &PathResult{
		Algorithm:        "Dijkstra",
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

	// Wenn das Ziel gefunden wurde, folgen wir jetzt wie bei Hänsel und Gretel
	// den "Brotkrumen" (prev) vom Ziel rückwärts zurück bis zum Start.
	if found {
		curr := target
		var revPath []graph.NodeID
		visitedPath := make(map[graph.NodeID]bool)

		for curr != start && curr != graph.NoNode {
			revPath = append(revPath, curr)
			visitedPath[curr] = true
			p := prev[curr]
			if visitedPath[p] || p == graph.NoNode {
				break // Sicherheitsbremse gegen Endlosschleifen
			}
			curr = p
		}
		if curr == start {
			revPath = append(revPath, start)
		}

		// Die Liste ist noch rückwärts (Ziel -> Start), also drehen wir sie um (Start -> Ziel).
		nPath := len(revPath)
		path := make([]graph.NodeID, nPath)
		for i := 0; i < nPath; i++ {
			path[i] = revPath[nPath-1-i]
		}

		// Doppelte Kreuzungen direkt hintereinander aussortieren.
		cleanedPath := make([]graph.NodeID, 0, len(path))
		for _, id := range path {
			if len(cleanedPath) == 0 || cleanedPath[len(cleanedPath)-1] != id {
				cleanedPath = append(cleanedPath, id)
			}
		}

		// Prüfen, ob der fertige Weg wirklich am Start beginnt und am Ziel endet.
		if len(cleanedPath) >= 2 && cleanedPath[0] == start && cleanedPath[len(cleanedPath)-1] == target {
			result.Path = cleanedPath
			// Gesamtlänge, Fahrzeit, Durchschnittstempo und Straßennamen berechnen.
			totalDist, totalTime, avgSpeed, streets := g.ComputePathMetrics(cleanedPath)
			result.TotalDistance = totalDist
			result.TravelTimeS = totalTime
			result.AvgSpeedKmh = avgSpeed
			result.CostMetric = g.CostMetric
			result.StreetNames = streets

			// GPS-Koordinaten für die grüne Linie auf der Karte sammeln.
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
