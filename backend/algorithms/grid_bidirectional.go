package algorithms

import (
	"container/heap"
	"math"
	"runtime"
	"time"

	"pathfinding-backend/graph"
)

// ============================================================================
// BIDIREKTIONALE SUCHE IM 2D-GITTER (Dijkstra & A* von beiden Seiten)
// ============================================================================
// Grundidee: Genau wie auf der Straßenkarte laufen hier zwei Suchwellen auf
// dem Kästchengitter aufeinander zu:
// - Vorwärtssuche (F) startet bei Start (A) und wächst Richtung Ziel (B).
// - Rückwärtssuche (B) startet bei Ziel (B) und wächst Richtung Start (A).
//
// Mit weight == 0 läuft der Bidirektionale Dijkstra (zwei Kreise).
// Mit weight > 0 läuft der Bidirektionale A* (zwei zielgerichtete Suchstrahlen).
// Sobald feststeht, dass kein kürzerer Treffpunkt mehr möglich ist, kleben wir
// beide Hälften am besten Treffpunkt ("meetingPoint") zusammen.
// ============================================================================

// GridBidirectional führt Bidirektionalen Dijkstra (weight=0) oder Bidirektionalen A* (weight>0) im 2D-Gitter aus.
func GridBidirectional(grid *graph.GridGraph, start, target graph.GridPoint, weight float64, recordTimelapse bool) *PathResult {
	algoName := "Bidirektionaler A*"
	if weight == 0 {
		algoName = "Bidirektionaler Dijkstra"
	}

	var mStart runtime.MemStats
	runtime.ReadMemStats(&mStart)
	startTime := time.Now()

	// Wenn Start oder Ziel blockiert sind, direkt abbrechen.
	if !grid.IsWalkable(start.X, start.Y) || !grid.IsWalkable(target.X, target.Y) {
		return &PathResult{
			Algorithm:       algoName,
			Found:           false,
			ExecutionTimeNs: time.Since(startTime).Nanoseconds(),
		}
	}

	cellSize := grid.CellSizeM
	if cellSize <= 0 {
		cellSize = 10.0
	}

	// Hilfsfunktion: Macht aus (x, y) eine eindeutige Nummer für unsere Tabellen.
	gridKey := func(x, y int) int {
		return y*grid.Width + x
	}

	// Doppelte Speicher-Tabellen: F = vom Start, B = vom Ziel.
	gScoreF := make(map[int]float64)         // Echte Strecke vom Start
	gScoreB := make(map[int]float64)         // Echte Strecke vom Ziel
	parentF := make(map[int]graph.GridPoint) // Wegweiser zurück zum Start
	parentB := make(map[int]graph.GridPoint) // Wegweiser weiter zum Ziel
	visitedF := make(map[int]bool)           // Vorwärts abgehakt?
	visitedB := make(map[int]bool)           // Rückwärts abgehakt?

	startKey := gridKey(start.X, start.Y)
	targetKey := gridKey(target.X, target.Y)

	gScoreF[startKey] = 0
	gScoreB[targetKey] = 0

	// Zwei To-Do-Listen anlegen: pqF für vorwärts, pqB für rückwärts.
	pqF := &GridPriorityQueue{}
	pqB := &GridPriorityQueue{}
	heap.Init(pqF)
	heap.Init(pqB)

	startHF := 0.0
	targetHB := 0.0
	if weight > 0 {
		startHF = weight * octileDistance(start.X, start.Y, target.X, target.Y, cellSize)
		targetHB = weight * octileDistance(target.X, target.Y, start.X, start.Y, cellSize)
	}

	heap.Push(pqF, &GridNodeItem{
		X:      start.X,
		Y:      start.Y,
		GScore: 0,
		FScore: startHF,
	})
	heap.Push(pqB, &GridNodeItem{
		X:      target.X,
		Y:      target.Y,
		GScore: 0,
		FScore: targetHB,
	})

	settledCount := 0
	relaxedCount := 0
	var timelapse []StepEvent

	if recordTimelapse {
		sLat, sLon := grid.ToGeo(start.X, start.Y)
		timelapse = append(timelapse, StepEvent{
			Step:  0,
			GridX: start.X,
			GridY: start.Y,
			Lat:   sLat,
			Lon:   sLon,
			Type:  "frontier_forward",
			Dist:  0,
		})
		tLat, tLon := grid.ToGeo(target.X, target.Y)
		timelapse = append(timelapse, StepEvent{
			Step:  0,
			GridX: target.X,
			GridY: target.Y,
			Lat:   tLat,
			Lon:   tLon,
			Type:  "frontier_backward",
			Dist:  0,
		})
	}

	// Alle 8 Richtungen (4 gerade, 4 diagonal).
	dirs := [][2]int{
		{0, 1}, {1, 0}, {0, -1}, {-1, 0},
		{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
	}

	// Bester bisher gefundener Treffpunkt beider Suchwellen.
	bestDist := math.Inf(1)
	meetingPoint := start
	found := false

	if start.X == target.X && start.Y == target.Y {
		found = true
		bestDist = 0
		meetingPoint = start
	} else {
		for pqF.Len() > 0 && pqB.Len() > 0 {
			topF := (*pqF)[0]
			topB := (*pqB)[0]

			// Wann dürfen wir sicher aufhören?
			// - Bei Dijkstra (weight == 0): Sobald die beiden kleinsten Radien zusammen >= bestDist sind.
			// - Bei A* (weight > 0): Sobald beide f-Schätzungen >= bestDist sind.
			if weight == 0 {
				if topF.GScore+topB.GScore >= bestDist {
					found = true
					break
				}
			} else {
				if topF.FScore >= bestDist && topB.FScore >= bestDist {
					found = true
					break
				}
			}

			// Immer die Seite mit dem kleineren f-Wert einen Schritt weiterlaufen lassen.
			if topF.FScore <= topB.FScore {
				// --- VORWÄRTSSCHRITT (vom Start) ---
				curr := heap.Pop(pqF).(*GridNodeItem)
				currKey := gridKey(curr.X, curr.Y)
				if visitedF[currKey] {
					continue
				}
				visitedF[currKey] = true
				settledCount++

				if recordTimelapse {
					lat, lon := grid.ToGeo(curr.X, curr.Y)
					timelapse = append(timelapse, StepEvent{
						Step:  settledCount,
						GridX: curr.X,
						GridY: curr.Y,
						Lat:   lat,
						Lon:   lon,
						Type:  "settled_forward",
						Dist:  curr.GScore,
					})
				}

				// Hat die Rückwärtssuche dieses Feld auch schon erreicht? -> Treffpunkt prüfen!
				if bCost, ok := gScoreB[currKey]; ok {
					if curr.GScore+bCost < bestDist {
						bestDist = curr.GScore + bCost
						meetingPoint = graph.GridPoint{X: curr.X, Y: curr.Y}
					}
				}

				for _, d := range dirs {
					nx := curr.X + d[0]
					ny := curr.Y + d[1]

					if !grid.IsWalkable(nx, ny) {
						continue
					}
					// Kein Eckenschneiden: Bei Diagonalen müssen beide Seitenfelder frei sein.
					if d[0] != 0 && d[1] != 0 {
						if !grid.IsWalkable(curr.X+d[0], curr.Y) || !grid.IsWalkable(curr.X, curr.Y+d[1]) {
							continue
						}
					}

					relaxedCount++
					moveCost := cellSize
					if d[0] != 0 && d[1] != 0 {
						moveCost = cellSize * math.Sqrt2
					}

					tentativeG := curr.GScore + moveCost
					nKey := gridKey(nx, ny)

					if oldG, ok := gScoreF[nKey]; !ok || tentativeG < oldG {
						gScoreF[nKey] = tentativeG
						parentF[nKey] = graph.GridPoint{X: curr.X, Y: curr.Y}

						h := 0.0
						if weight > 0 {
							h = weight * octileDistance(nx, ny, target.X, target.Y, cellSize)
						}

						heap.Push(pqF, &GridNodeItem{
							X:      nx,
							Y:      ny,
							GScore: tentativeG,
							FScore: tentativeG + h,
						})

						if recordTimelapse {
							nLat, nLon := grid.ToGeo(nx, ny)
							timelapse = append(timelapse, StepEvent{
								Step:  settledCount,
								GridX: nx,
								GridY: ny,
								Lat:   nLat,
								Lon:   nLon,
								Type:  "frontier_forward",
								Dist:  tentativeG,
							})
						}
					}

					// Prüfen, ob dieses Nachbarfeld schon von der Rückwärtssuche entdeckt wurde.
					if bCost, ok := gScoreB[nKey]; ok {
						if tentativeG+bCost < bestDist {
							bestDist = tentativeG + bCost
							meetingPoint = graph.GridPoint{X: nx, Y: ny}
						}
					}
				}
			} else {
				// --- RÜCKWÄRTSSCHRITT (vom Ziel) ---
				curr := heap.Pop(pqB).(*GridNodeItem)
				currKey := gridKey(curr.X, curr.Y)
				if visitedB[currKey] {
					continue
				}
				visitedB[currKey] = true
				settledCount++

				if recordTimelapse {
					lat, lon := grid.ToGeo(curr.X, curr.Y)
					timelapse = append(timelapse, StepEvent{
						Step:  settledCount,
						GridX: curr.X,
						GridY: curr.Y,
						Lat:   lat,
						Lon:   lon,
						Type:  "settled_backward",
						Dist:  curr.GScore,
					})
				}

				// Hat die Vorwärtssuche dieses Feld auch schon erreicht? -> Treffpunkt prüfen!
				if fCost, ok := gScoreF[currKey]; ok {
					if fCost+curr.GScore < bestDist {
						bestDist = fCost + curr.GScore
						meetingPoint = graph.GridPoint{X: curr.X, Y: curr.Y}
					}
				}

				for _, d := range dirs {
					nx := curr.X + d[0]
					ny := curr.Y + d[1]

					if !grid.IsWalkable(nx, ny) {
						continue
					}
					// Kein Eckenschneiden: Beide geraden Nachbarn müssen begehbar sein.
					if d[0] != 0 && d[1] != 0 {
						if !grid.IsWalkable(curr.X+d[0], curr.Y) || !grid.IsWalkable(curr.X, curr.Y+d[1]) {
							continue
						}
					}

					relaxedCount++
					moveCost := cellSize
					if d[0] != 0 && d[1] != 0 {
						moveCost = cellSize * math.Sqrt2
					}

					tentativeG := curr.GScore + moveCost
					nKey := gridKey(nx, ny)

					if oldG, ok := gScoreB[nKey]; !ok || tentativeG < oldG {
						gScoreB[nKey] = tentativeG
						parentB[nKey] = graph.GridPoint{X: curr.X, Y: curr.Y}

						h := 0.0
						if weight > 0 {
							// Rückwärts-Kompass zeigt natürlich in Richtung START!
							h = weight * octileDistance(nx, ny, start.X, start.Y, cellSize)
						}

						heap.Push(pqB, &GridNodeItem{
							X:      nx,
							Y:      ny,
							GScore: tentativeG,
							FScore: tentativeG + h,
						})

						if recordTimelapse {
							nLat, nLon := grid.ToGeo(nx, ny)
							timelapse = append(timelapse, StepEvent{
								Step:  settledCount,
								GridX: nx,
								GridY: ny,
								Lat:   nLat,
								Lon:   nLon,
								Type:  "frontier_backward",
								Dist:  tentativeG,
							})
						}
					}

					// Prüfen, ob dieses Nachbarfeld schon von der Vorwärtssuche entdeckt wurde.
					if fCost, ok := gScoreF[nKey]; ok {
						if fCost+tentativeG < bestDist {
							bestDist = fCost + tentativeG
							meetingPoint = graph.GridPoint{X: nx, Y: ny}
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
		Algorithm:        algoName,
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

	// Beide Hälften am Treffpunkt ("meetingPoint") zu einem durchgehenden Weg verkleben.
	if found {
		result.TotalDistance = bestDist

		// Teil 1: Vom Treffpunkt rückwärts zum Start einsammeln...
		var fwdPath []graph.GridPoint
		curr := meetingPoint
		for curr != start {
			fwdPath = append(fwdPath, curr)
			currKey := gridKey(curr.X, curr.Y)
			curr = parentF[currKey]
		}
		fwdPath = append(fwdPath, start)

		// ...und umdrehen (Start -> ... -> Treffpunkt).
		for i, j := 0, len(fwdPath)-1; i < j; i, j = i+1, j-1 {
			fwdPath[i], fwdPath[j] = fwdPath[j], fwdPath[i]
		}

		// Teil 2: Vom Treffpunkt über parentB direkt weiter bis zum Ziel anhängen.
		curr = meetingPoint
		for curr != target {
			currKey := gridKey(curr.X, curr.Y)
			curr = parentB[currKey]
			fwdPath = append(fwdPath, curr)
		}

		result.GridPath = fwdPath
		coords := make([][2]float64, len(fwdPath))
		for i, pt := range fwdPath {
			lat, lon := grid.ToGeo(pt.X, pt.Y)
			coords[i] = [2]float64{lat, lon}
		}
		result.Coordinates = coords
	}

	return result
}
