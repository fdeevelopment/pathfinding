package algorithms

import (
	"container/heap"
	"math"
	"runtime"
	"time"

	"pathfinding-backend/graph"
)

// ============================================================================
// 2D-GITTER-SUCHE: DIJKSTRA, STANDARD A* & WEIGHTED A* AUF KÄSTCHEN
// ============================================================================
// Diese Funktion ist ein 3-in-1-Algorithmus für das 2D-Kästchengitter (wie ein
// Schachbrett mit Wänden/Hindernissen). Über den Parameter "weight" (w) steuern wir:
// - weight == 0   -> Grid Dijkstra (kein Kompass, schaut gleichmäßig in alle Richtungen)
// - weight == 1.0 -> Grid A* (mit perfektem Octile-Kompass, findet garantiert kürzesten Weg)
// - weight > 1.0  -> Grid Weighted A* (ungeduldiger, schneller, evtl. kleine Umwege)
//
// Bewegung auf dem Gitter:
// Man darf in alle 8 Richtungen gehen (oben, unten, links, rechts + 4 Diagonalen).
// Ein gerader Schritt kostet 1 Kästchen, ein diagonaler Schritt kostet Wurzel(2) ≈ 1,414
// (Satz des Pythagoras!). Durch eine Wandecke hindurch darf man NICHT abkürzen.
// ============================================================================

// GridAStar führt Dijkstra, A* oder Weighted A* auf einem 2D-Gitter aus.
func GridAStar(grid *graph.GridGraph, start, target graph.GridPoint, weight float64, recordTimelapse bool) *PathResult {
	// Passenden Namen je nach Gewichtsfaktor wählen.
	algoName := "Grid A*"
	if weight > 1.0 {
		algoName = "Grid Weighted A*"
	} else if weight == 0 {
		algoName = "Grid Dijkstra"
	}

	var mStart runtime.MemStats
	runtime.ReadMemStats(&mStart)
	startTime := time.Now()

	// Wenn Start oder Ziel selbst in einer Wand liegen, gibt es natürlich keinen Weg.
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

	// Trick: Wir rechnen eine 2D-Position (x, y) in eine einzige Zahl um (Zeile * Breite + Spalte),
	// damit wir sie leicht als Schlüssel in unseren Nachschlagetabellen (Maps) verwenden können.
	gridKey := func(x, y int) int {
		return y*grid.Width + x
	}

	gScore := make(map[int]float64)         // Echte bisherige Strecke bis zu jedem Kästchen
	parent := make(map[int]graph.GridPoint) // Von welchem Nachbarkästchen kamen wir?
	visited := make(map[int]bool)           // Kästchen schon fertig abgehakt?

	startKey := gridKey(start.X, start.Y)
	gScore[startKey] = 0

	// To-Do-Liste (Min-Heap) für Kästchen anlegen und Startkästchen hineinlegen.
	pq := &GridPriorityQueue{}
	heap.Init(pq)
	startH := 0.0
	if weight > 0 {
		// Octile-Distanz = kürzester möglicher Weg auf einem 8-Richtungs-Gitter ohne Wände.
		startH = weight * octileDistance(start.X, start.Y, target.X, target.Y, cellSize)
	}
	heap.Push(pq, &GridNodeItem{
		X:      start.X,
		Y:      start.Y,
		GScore: 0,
		FScore: startH,
	})

	settledCount := 0
	relaxedCount := 0
	var timelapse []StepEvent

	if recordTimelapse {
		lat, lon := grid.ToGeo(start.X, start.Y)
		timelapse = append(timelapse, StepEvent{
			Step:  0,
			GridX: start.X,
			GridY: start.Y,
			Lat:   lat,
			Lon:   lon,
			Type:  "frontier",
			Dist:  0,
		})
	}

	found := false
	targetKey := gridKey(target.X, target.Y)

	// Alle 8 Bewegungsrichtungen als (dx, dy):
	// Zuerst die 4 geraden Richtungen (Kosten = 1), dann die 4 Diagonalen (Kosten = √2).
	dirs := [][2]int{
		{0, 1}, {1, 0}, {0, -1}, {-1, 0},
		{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
	}

	// Hauptschleife: Immer das Kästchen mit dem kleinsten f-Wert prüfen.
	for pq.Len() > 0 {
		top := heap.Pop(pq).(*GridNodeItem)
		currKey := gridKey(top.X, top.Y)

		if visited[currKey] {
			continue
		}
		visited[currKey] = true
		settledCount++

		if recordTimelapse {
			lat, lon := grid.ToGeo(top.X, top.Y)
			timelapse = append(timelapse, StepEvent{
				Step:  settledCount,
				GridX: top.X,
				GridY: top.Y,
				Lat:   lat,
				Lon:   lon,
				Type:  "settled",
				Dist:  top.GScore,
			})
		}

		// Zielkästchen erreicht!
		if top.X == target.X && top.Y == target.Y {
			found = true
			break
		}

		// Alle 8 Nachbarkästchen rund um das aktuelle Feld anschauen.
		for _, d := range dirs {
			nx := top.X + d[0]
			ny := top.Y + d[1]

			// Ist das Nachbarfeld außerhalb des Gitters oder eine Wand? -> Überspringen.
			if !grid.IsWalkable(nx, ny) {
				continue
			}

			// "Kein Eckenschneiden" (No-Corner-Cutting):
			// Wenn wir diagonal gehen wollen, müssen BEIDE angrenzenden geraden Nachbarn frei sein,
			// sonst würden wir uns diagonal durch eine Wandecke hindurchquetschen!
			if d[0] != 0 && d[1] != 0 {
				if !grid.IsWalkable(top.X+d[0], top.Y) || !grid.IsWalkable(top.X, top.Y+d[1]) {
					continue
				}
			}

			relaxedCount++
			// Schrittkosten berechnen: gerade = 1 * Zellengröße, diagonal = √2 * Zellengröße.
			moveCost := cellSize
			if d[0] != 0 && d[1] != 0 {
				moveCost = cellSize * math.Sqrt2
			}

			tentativeG := top.GScore + moveCost
			nKey := gridKey(nx, ny)

			// Falls dieses Kästchen neu ist oder wir einen kürzeren Weg dorthin gefunden haben:
			if oldG, ok := gScore[nKey]; !ok || tentativeG < oldG {
				gScore[nKey] = tentativeG
				parent[nKey] = graph.GridPoint{X: top.X, Y: top.Y}

				h := 0.0
				if weight > 0 {
					h = weight * octileDistance(nx, ny, target.X, target.Y, cellSize)
				}

				heap.Push(pq, &GridNodeItem{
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
						Type:  "frontier",
						Dist:  tentativeG,
					})
				}
			}
		}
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
		Optimal:          weight <= 1.0, // Optimal für Dijkstra (0) und A* (1), nicht für Weighted A* (>1)
		OptimalityRatio:  1.0,
		MemoryAllocBytes: mEnd.TotalAlloc - mStart.TotalAlloc,
		TimelapseEvents:  timelapse,
	}

	// Gefundenen Pfad vom Ziel rückwärts über "parent" bis zum Start zusammenbauen.
	if found {
		result.TotalDistance = gScore[targetKey]
		curr := target
		var path []graph.GridPoint
		for curr != start {
			path = append([]graph.GridPoint{curr}, path...)
			currKey := gridKey(curr.X, curr.Y)
			curr = parent[currKey]
		}
		path = append([]graph.GridPoint{start}, path...)
		result.GridPath = path

		coords := make([][2]float64, len(path))
		for i, pt := range path {
			lat, lon := grid.ToGeo(pt.X, pt.Y)
			coords[i] = [2]float64{lat, lon}
		}
		result.Coordinates = coords
	}

	return result
}
