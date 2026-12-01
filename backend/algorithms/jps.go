package algorithms

import (
	"container/heap"
	"math"
	"runtime"
	"time"

	"pathfinding-backend/graph"
)

// ============================================================================
// JUMP POINT SEARCH (JPS – Der "Sprint-Modus" für A* auf 2D-Gittern!)
// ============================================================================
// Grundidee: Auf einem leeren Kästchenfeld gibt es unzählige gleich lange Wege
// (erst rechts dann hoch, erst hoch dann rechts, im Zickzack usw.). Normaler A*
// prüft dabei mühsam jedes einzelne Kästchen dazwischen.
//
// Der Trick von JPS ("Symmetrie-Brechen"):
// Statt jedes leere Kästchen auf die To-Do-Liste zu setzen, SPRINTET JPS
// einfach geradeaus oder diagonal weiter, bis etwas Interessantes passiert:
//   1. Das Ziel ist erreicht.
//   2. Eine Wand ist zu Ende -> plötzlich entsteht eine Abzweigung um die Ecke
//      (ein sogenannter "Forced Neighbor" = erzwungener Nachbar).
//   3. Bei einem Diagonal-Sprint findet ein seitlicher Blick einen Sprungpunkt.
//
// Nur solche wichtigen Eckpunkte ("Jump Points") landen in der To-Do-Liste!
// Ergebnis: JPS ist auf 2D-Gittern oft 15x bis 35x schneller als A* und findet
// trotzdem GARANTIERT den exakt kürzesten Weg!
// ============================================================================

// GridNodeItem ist ein Eintrag in der To-Do-Liste für alle 2D-Gitter-Algorithmen.
type GridNodeItem struct {
	X      int     // Spalte im Gitter
	Y      int     // Zeile im Gitter
	GScore float64 // Echte bisherige Strecke vom Start
	FScore float64 // GScore + geschätzter Restweg zum Ziel (danach wird sortiert!)
	Index  int     // Position im Heap
}

// GridPriorityQueue ist die sortierte Warteschlange (Min-Heap) für Gitter-Felder.
// Go's "container/heap" braucht genau diese 5 kleinen Methoden (Len, Less, Swap, Push, Pop).
type GridPriorityQueue []*GridNodeItem

func (pq GridPriorityQueue) Len() int           { return len(pq) }
func (pq GridPriorityQueue) Less(i, j int) bool { return pq[i].FScore < pq[j].FScore } // Kleinster FScore liegt immer oben!
func (pq GridPriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].Index = i
	pq[j].Index = j
}
func (pq *GridPriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*GridNodeItem)
	item.Index = n
	*pq = append(*pq, item)
}
func (pq *GridPriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.Index = -1
	*pq = old[0 : n-1]
	return item
}

// octileDistance ist unser Kompass (Heuristik) für ein 2D-Gitter mit 8 Richtungen.
// Erklärung: Wenn man dx Kästchen nach rechts und dy nach oben muss, geht man am besten
// so oft wie möglich diagonal (dMin Schritte à √2) und den Rest geradeaus (dMax - dMin Schritte à 1).
func octileDistance(x1, y1, x2, y2 int, cellSize float64) float64 {
	dx := math.Abs(float64(x1 - x2))
	dy := math.Abs(float64(y1 - y2))
	dMin := math.Min(dx, dy)
	dMax := math.Max(dx, dy)
	return (dMin*math.Sqrt2 + (dMax - dMin)) * cellSize
}

// JPS führt Jump Point Search auf dem 2D-Gitter aus.
func JPS(grid *graph.GridGraph, start, target graph.GridPoint, recordTimelapse bool) *PathResult {
	var mStart runtime.MemStats
	runtime.ReadMemStats(&mStart)
	startTime := time.Now()

	if !grid.IsWalkable(start.X, start.Y) || !grid.IsWalkable(target.X, target.Y) {
		return &PathResult{
			Algorithm:       "Jump Point Search (JPS)",
			Found:           false,
			ExecutionTimeNs: time.Since(startTime).Nanoseconds(),
		}
	}

	cellSize := grid.CellSizeM
	if cellSize <= 0 {
		cellSize = 10.0
	}

	gridKey := func(x, y int) int {
		return y*grid.Width + x
	}

	gScore := make(map[int]float64)         // Echte Strecke bis zu jedem Sprungpunkt
	parent := make(map[int]graph.GridPoint) // Von welchem Sprungpunkt sind wir hierher gesprungen?
	visited := make(map[int]bool)           // Sprungpunkt schon abgehakt?

	startKey := gridKey(start.X, start.Y)
	gScore[startKey] = 0

	pq := &GridPriorityQueue{}
	heap.Init(pq)
	startH := octileDistance(start.X, start.Y, target.X, target.Y, cellSize)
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

	// Hauptschleife: Fast wie bei A*, aber statt Nachbar-Kästchen springen wir direkt zu Jump Points!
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

		// Ziel erreicht -> fertig!
		if top.X == target.X && top.Y == target.Y {
			found = true
			break
		}

		// Statt blind in alle 8 Richtungen zu gucken, fragen wir getJPSDirections,
		// welche Richtungen von hier aus überhaupt Sinn ergeben (kein Zurücklaufen!).
		p, hasParent := parent[currKey]
		dirs := getJPSDirections(grid, top.X, top.Y, p, hasParent)

		// In jede sinnvolle Richtung lossprinten ("jump"), bis ein Sprungpunkt gefunden wird.
		for _, dir := range dirs {
			jpX, jpY := jump(grid, top.X, top.Y, dir[0], dir[1], target.X, target.Y)
			if jpX == -1 {
				continue // Sackgasse / Wand -> nichts Interessantes in dieser Richtung.
			}
			relaxedCount++

			// Entfernung dieses ganzen Sprungs direkt ausrechnen und wie bei A* bewerten.
			jumpDist := octileDistance(top.X, top.Y, jpX, jpY, cellSize)
			tentativeG := top.GScore + jumpDist
			jpKey := gridKey(jpX, jpY)

			if oldG, ok := gScore[jpKey]; !ok || tentativeG < oldG {
				gScore[jpKey] = tentativeG
				parent[jpKey] = graph.GridPoint{X: top.X, Y: top.Y}
				h := octileDistance(jpX, jpY, target.X, target.Y, cellSize)
				heap.Push(pq, &GridNodeItem{
					X:      jpX,
					Y:      jpY,
					GScore: tentativeG,
					FScore: tentativeG + h,
				})

				if recordTimelapse {
					jLat, jLon := grid.ToGeo(jpX, jpY)
					timelapse = append(timelapse, StepEvent{
						Step:  settledCount,
						GridX: jpX,
						GridY: jpY,
						Lat:   jLat,
						Lon:   jLon,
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
		Algorithm:        "Jump Point Search (JPS)",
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

	if found {
		result.TotalDistance = gScore[targetKey]
		// 1. Erstmal nur die weit auseinanderliegenden Sprungpunkte (Ecken) einsammeln.
		curr := target
		var jumpPoints []graph.GridPoint
		for curr != start {
			jumpPoints = append([]graph.GridPoint{curr}, jumpPoints...)
			currKey := gridKey(curr.X, curr.Y)
			curr = parent[currKey]
		}
		jumpPoints = append([]graph.GridPoint{start}, jumpPoints...)

		// 2. Weil JPS ganze Flure übersprungen hat, füllen wir jetzt die übersprungenen
		// Zwischen-Kästchen zwischen je zwei Sprungpunkten mit einer geraden Linie wieder auf.
		var fullGridPath []graph.GridPoint
		for i := 0; i < len(jumpPoints)-1; i++ {
			p1 := jumpPoints[i]
			p2 := jumpPoints[i+1]
			seg := interpolateGridLine(p1.X, p1.Y, p2.X, p2.Y)
			if i > 0 && len(seg) > 0 {
				seg = seg[1:] // Verbindungspunkt nicht doppelt hinzufügen
			}
			fullGridPath = append(fullGridPath, seg...)
		}

		if len(fullGridPath) == 0 {
			fullGridPath = []graph.GridPoint{start, target}
		}

		result.GridPath = fullGridPath
		coords := make([][2]float64, len(fullGridPath))
		for i, pt := range fullGridPath {
			lat, lon := grid.ToGeo(pt.X, pt.Y)
			coords[i] = [2]float64{lat, lon}
		}
		result.Coordinates = coords
	}

	return result
}

// jump ist der "Sprint" von JPS: Ruft sich selbst immer wieder einen Schritt weiter
// in Richtung (dx, dy) auf, bis entweder eine Wand kommt (-1, -1) oder ein wichtiger
// Sprungpunkt (Ziel oder Ecke an einer Wand) entdeckt wird.
func jump(grid *graph.GridGraph, x, y, dx, dy, targetX, targetY int) (int, int) {
	nx := x + dx
	ny := y + dy

	// Gegen eine Wand oder aus der Karte gelaufen -> Sackgasse!
	if !grid.IsWalkable(nx, ny) {
		return -1, -1
	}

	// KEIN ECKENSCHNEIDEN (No-Corner-Cutting):
	// Ein diagonaler Schritt ist verboten, wenn links oder rechts davon eine Wand klebt.
	if dx != 0 && dy != 0 {
		if !grid.IsWalkable(x+dx, y) || !grid.IsWalkable(x, y+dy) {
			return -1, -1
		}
	}

	// Volltreffer: Ziel erreicht -> sofort anhalten und melden!
	if nx == targetX && ny == targetY {
		return nx, ny
	}

	// Prüfen, ob wir an einer interessanten Ecke ("Forced Neighbor") vorbeikommen:
	if dx != 0 && dy != 0 {
		// Wenn wir diagonal sprinten, schauen wir kurz horizontal und vertikal zur Seite.
		// Entdeckt einer dieser Seitenblicke einen Sprungpunkt, müssen wir hier anhalten!
		jx, _ := jump(grid, nx, ny, dx, 0, targetX, targetY)
		if jx != -1 {
			return nx, ny
		}
		_, jy := jump(grid, nx, ny, 0, dy, targetX, targetY)
		if jy != -1 {
			return nx, ny
		}
	} else if dx != 0 {
		// Waagerechter Sprint: War hinter uns oben/unten eine Wand und jetzt ist es plötzlich frei?
		// Dann können wir hier abbiegen -> Sprungpunkt!
		if !grid.IsWalkable(nx-dx, ny+1) && grid.IsWalkable(nx, ny+1) {
			return nx, ny
		}
		if !grid.IsWalkable(nx-dx, ny-1) && grid.IsWalkable(nx, ny-1) {
			return nx, ny
		}
	} else {
		// Senkrechter Sprint: War hinter uns links/rechts eine Wand und jetzt ist es plötzlich frei?
		// Dann können wir hier abbiegen -> Sprungpunkt!
		if !grid.IsWalkable(nx+1, ny-dy) && grid.IsWalkable(nx+1, ny) {
			return nx, ny
		}
		if !grid.IsWalkable(nx-1, ny-dy) && grid.IsWalkable(nx-1, ny) {
			return nx, ny
		}
	}

	// Noch nichts Interessantes passiert -> einfach noch einen Schritt weiter sprinten!
	return jump(grid, nx, ny, dx, dy, targetX, targetY)
}

// getJPSDirections filtert alle überflüssigen Richtungen weg ("Pruning"):
// Wenn wir z. B. von links nach rechts angekommen sind, müssen wir nicht wieder zurück
// nach links schauen – nur geradeaus weiter und ggf. um eine Wand herum abbiegen!
func getJPSDirections(grid *graph.GridGraph, x, y int, p graph.GridPoint, hasParent bool) [][2]int {
	// Ganz am Startpunkt haben wir noch keine Laufrichtung -> alle freien Richtungen probieren.
	if !hasParent {
		var validDirs [][2]int
		for _, d := range [][2]int{
			{0, 1}, {1, 0}, {0, -1}, {-1, 0},
			{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
		} {
			if !grid.IsWalkable(x+d[0], y+d[1]) {
				continue
			}
			if d[0] != 0 && d[1] != 0 {
				if !grid.IsWalkable(x+d[0], y) || !grid.IsWalkable(x, y+d[1]) {
					continue
				}
			}
			validDirs = append(validDirs, d)
		}
		return validDirs
	}

	// Aus dem Vorgänger p berechnen, aus welcher Richtung (-1, 0 oder +1) wir gekommen sind.
	dx := x - p.X
	dy := y - p.Y
	if dx != 0 {
		dx = dx / int(math.Abs(float64(dx)))
	}
	if dy != 0 {
		dy = dy / int(math.Abs(float64(dy)))
	}

	var dirs [][2]int

	if dx != 0 && dy != 0 {
		// Wir kamen diagonal an: Weiterhin horizontal, vertikal und diagonal nach vorne suchen.
		if grid.IsWalkable(x+dx, y) {
			dirs = append(dirs, [2]int{dx, 0})
		}
		if grid.IsWalkable(x, y+dy) {
			dirs = append(dirs, [2]int{0, dy})
		}
		if grid.IsWalkable(x+dx, y+dy) && grid.IsWalkable(x+dx, y) && grid.IsWalkable(x, y+dy) {
			dirs = append(dirs, [2]int{dx, dy})
		}
	} else if dx != 0 {
		// Wir kamen waagerecht an: Geradeaus weiter + abbiegen, falls neben einer Wand plötzlich Platz ist.
		if grid.IsWalkable(x+dx, y) {
			dirs = append(dirs, [2]int{dx, 0})
		}
		if !grid.IsWalkable(x-dx, y+1) && grid.IsWalkable(x, y+1) {
			dirs = append(dirs, [2]int{0, 1})
			if grid.IsWalkable(x+dx, y) && grid.IsWalkable(x+dx, y+1) {
				dirs = append(dirs, [2]int{dx, 1})
			}
		}
		if !grid.IsWalkable(x-dx, y-1) && grid.IsWalkable(x, y-1) {
			dirs = append(dirs, [2]int{0, -1})
			if grid.IsWalkable(x+dx, y) && grid.IsWalkable(x+dx, y-1) {
				dirs = append(dirs, [2]int{dx, -1})
			}
		}
	} else {
		// Wir kamen senkrecht an: Geradeaus weiter + abbiegen, falls neben einer Wand plötzlich Platz ist.
		if grid.IsWalkable(x, y+dy) {
			dirs = append(dirs, [2]int{0, dy})
		}
		if !grid.IsWalkable(x+1, y-dy) && grid.IsWalkable(x+1, y) {
			dirs = append(dirs, [2]int{1, 0})
			if grid.IsWalkable(x, y+dy) && grid.IsWalkable(x+1, y+dy) {
				dirs = append(dirs, [2]int{1, dy})
			}
		}
		if !grid.IsWalkable(x-1, y-dy) && grid.IsWalkable(x-1, y) {
			dirs = append(dirs, [2]int{-1, 0})
			if grid.IsWalkable(x, y+dy) && grid.IsWalkable(x-1, y+dy) {
				dirs = append(dirs, [2]int{-1, dy})
			}
		}
	}

	return dirs
}

// interpolateGridLine verbindet zwei weit entfernte Sprungpunkte (x0, y0) und (x1, y1)
// wieder Kästchen für Kästchen (Bresenham-Linienalgorithmus), damit man auf dem Bildschirm
// eine durchgehende Linie statt nur einzelner Punkte sieht.
func interpolateGridLine(x0, y0, x1, y1 int) []graph.GridPoint {
	var points []graph.GridPoint
	dx := int(math.Abs(float64(x1 - x0)))
	dy := int(math.Abs(float64(y1 - y0)))
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx - dy

	cx, cy := x0, y0
	for {
		points = append(points, graph.GridPoint{X: cx, Y: cy})
		if cx == x1 && cy == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			cx += sx
		}
		if e2 < dx {
			err += dx
			cy += sy
		}
	}
	return points
}
