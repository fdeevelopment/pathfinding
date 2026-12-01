package algorithms

import (
	"container/heap"
	"math"
	"runtime"
	"time"

	"pathfinding-backend/graph"
)

// ============================================================================
// CONTRACTION HIERARCHIES (CH – Der "Navi-Turbo" mit Autobahn-Abkürzungen!)
// ============================================================================
// Warum kann Google Maps in wenigen Millisekunden eine Route quer durch ganz
// Europa berechnen? Genau wegen solcher Tricks!
//
// CH arbeitet in ZWEI Phasen:
//
// PHASE 1: VORBERECHNUNG (einmalig beim Serverstart, dauert ~300 ms)
// - Jede Kreuzung bekommt einen "Rang" (Wichtigkeit): Kleine Nebenstraßen haben
//   einen niedrigen Rang, große Hauptstraßen/Autobahnen einen hohen Rang.
// - Nun werden die unwichtigen Kreuzungen nacheinander "weggekürzt" (kontrahiert).
// - Wenn der schnellste Weg von A nach C über die weggekürzte Kreuzung B lief,
//   bauen wir eine künstliche Abkürzung ("Shortcut") direkt von A nach C ein!
//
// PHASE 2: ROUTEN-ABFRAGE (superschnell, oft 800x bis 3500x schneller als Dijkstra!)
// - Wir starten wieder eine Suche vom Start und eine vom Ziel.
// - Der Geniestreich: Beide Suchen dürfen NUR "BERGAUF" laufen – also immer
//   nur zu Kreuzungen mit HÖHEREM Rang (von der Spielstraße auf die Landstraße
//   auf die Autobahn). Dadurch muss man fast gar keine Nebenstraßen mehr prüfen!
// - Wo sich beide "oben" treffen, steht der kürzeste Weg fest.
// - Ganz am Ende werden alle benutzten Abkürzungen (Shortcuts) wieder in echte
//   Straßen "entpackt" (unpackForward).
// ============================================================================

// ShortcutEdge ist entweder eine normale Straße oder eine künstliche Abkürzung (Shortcut).
type ShortcutEdge struct {
	From       graph.NodeID
	To         graph.NodeID
	Weight     float64
	MidNode    graph.NodeID // Falls Abkürzung: Welche Kreuzung wurde in der Mitte übersprungen? (wichtig zum Entpacken!)
	IsShortcut bool         // true = künstliche Abkürzung, false = echte Straße
}

// ContractionHierarchies speichert das fertig vorberechnete "Autobahn-Netz".
type ContractionHierarchies struct {
	Graph       *graph.Graph
	Ranks       []int                   // Wichtigkeit (Rang) jeder Kreuzung (höher = wichtiger)
	UpEdges     [][]ShortcutEdge        // Nur Kanten, die "bergauf" führen (zu höherem Rang) -> für Vorwärtssuche
	DownEdges   [][]ShortcutEdge        // Rückwärts-Kanten, die vom Ziel "bergauf" führen -> für Rückwärtssuche
	Shortcuts   map[uint64]graph.NodeID // Lexikon zum Entpacken: (Start << 32 | Ziel) -> übersprungene Mittel-Kreuzung
	PreprocTime time.Duration           // Wie lange die einmalige Vorberechnung gedauert hat
}

// PreprocessCH erledigt Phase 1: Ordnet alle Kreuzungen nach Wichtigkeit und baut nötige Abkürzungen ein.
func PreprocessCH(g *graph.Graph) *ContractionHierarchies {
	startTime := time.Now()
	n := len(g.Nodes)

	ch := &ContractionHierarchies{
		Graph:     g,
		Ranks:     make([]int, n),
		UpEdges:   make([][]ShortcutEdge, n),
		DownEdges: make([][]ShortcutEdge, n),
		Shortcuts: make(map[uint64]graph.NodeID),
	}

	// Erstmal alle echten Straßen in eine Arbeitskopie übertragen, damit wir das
	// Original-Straßennetz (für Dijkstra und A*) nicht verändern.
	contractOut := make([][]ShortcutEdge, n)
	contractIn := make([][]ShortcutEdge, n)
	for u := 0; u < n; u++ {
		uID := graph.NodeID(u)
		for _, e := range g.OutEdges[u] {
			scE := ShortcutEdge{
				From:       uID,
				To:         e.To,
				Weight:     e.Weight,
				IsShortcut: false,
			}
			contractOut[u] = append(contractOut[u], scE)
			contractIn[e.To] = append(contractIn[e.To], scE)
		}
	}

	contracted := make([]bool, n) // Welche Kreuzungen wurden schon "weggekürzt"?
	ranks := make([]int, n)

	// Wir sortieren die Kreuzungen nach Anzahl ihrer Straßen (Grad):
	// Kreuzungen mit wenigen Straßen (Sackgassen, kleine Nebenstraßen) kürzen wir ZUERST weg!
	// Große Verkehrsknoten bleiben bis zum Schluss übrig und bekommen den höchsten Rang.
	pqOrder := &chPriorityQueue{}
	heap.Init(pqOrder)
	for i := 0; i < n; i++ {
		deg := float64(len(contractOut[i]) + len(contractIn[i]))
		heap.Push(pqOrder, &chItem{node: graph.NodeID(i), d: deg})
	}

	currentRank := 0
	for pqOrder.Len() > 0 {
		top := heap.Pop(pqOrder).(*chItem)
		v := top.node
		if contracted[v] {
			continue
		}

		// Kreuzung v bekommt jetzt ihren Rang und wird aus dem aktiven Netz "herausgenommen".
		contracted[v] = true
		ranks[v] = currentRank
		currentRank++

		// Jetzt prüfen wir alle Paare (u -> v -> w), die über v geführt haben:
		// Brauchen wir eine Abkürzung direkt von u nach w, damit kein kürzester Weg verloren geht?
		inEdges := contractIn[v]
		outEdges := contractOut[v]

		for _, inE := range inEdges {
			u := inE.From
			if contracted[u] {
				continue
			}
			for _, outE := range outEdges {
				w := outE.To
				if contracted[w] || u == w {
					continue
				}

				// So viel kostet der Weg u -> v -> w.
				pathWeight := inE.Weight + outE.Weight

				// Schneller Check: Gibt es schon eine direkte Straße u -> w, die mindestens genauso kurz ist?
				// Wenn ja, brauchen wir gar keine Abkürzung!
				hasShorterDirect := false
				for _, e := range contractOut[u] {
					if e.To == w && e.Weight <= pathWeight {
						hasShorterDirect = true
						break
					}
				}
				if hasShorterDirect {
					continue
				}

				// "Zeugen-Suche" (Witness Search):
				// Wir schauen kurz mit einem Mini-Dijkstra, ob es OHNE v einen anderen Weg von u nach w
				// gibt, der genauso schnell oder schneller ist.
				witnessDist := chWitnessSearchLocal(contractOut, contracted, u, w, v, pathWeight)
				if witnessDist > pathWeight {
					// Kein besserer Umweg gefunden -> der Weg über v war wirklich der kürzeste!
					// Also legen wir jetzt eine künstliche Abkürzung (Shortcut) u -> w an
					// und merken uns v als die übersprungene Mittel-Kreuzung.
					key := (uint64(u) << 32) | uint64(w)
					if _, exists := ch.Shortcuts[key]; !exists {
						ch.Shortcuts[key] = v
						sc := ShortcutEdge{
							From:       u,
							To:         w,
							Weight:     pathWeight,
							MidNode:    v,
							IsShortcut: true,
						}
						contractOut[u] = append(contractOut[u], sc)
						contractIn[w] = append(contractIn[w], sc)
					}
				}
			}
		}
	}

	ch.Ranks = ranks

	// Zum Schluss sortieren wir alle Straßen und Abkürzungen in zwei getrennte Listen:
	// - UpEdges: nur Kanten, die zu einem HÖHEREN Rang führen (Vorwärtssuche fährt bergauf)
	// - DownEdges: Kanten, die von einem HÖHEREN Rang herunterkommen (Rückwärtssuche fährt rückwärts bergauf)
	for u := 0; u < n; u++ {
		uID := graph.NodeID(u)
		uRank := ranks[u]

		for _, e := range contractOut[u] {
			vID := e.To
			vRank := ranks[vID]

			if uRank < vRank {
				ch.UpEdges[uID] = append(ch.UpEdges[uID], e)
			}
			if uRank > vRank {
				ch.DownEdges[vID] = append(ch.DownEdges[vID], e)
			}
		}
	}

	ch.PreprocTime = time.Since(startTime)
	return ch
}

// chWitnessSearchLocal ist die kurze "Zeugen-Suche" während der Vorberechnung:
// Sie sucht einen Alternativweg von u nach w, der v NICHT benutzt (maximal 50 Schritte,
// damit die Vorberechnung schön schnell bleibt).
func chWitnessSearchLocal(contractOut [][]ShortcutEdge, contracted []bool, u, w, v graph.NodeID, maxWeight float64) float64 {
	dist := make(map[graph.NodeID]float64)
	dist[u] = 0

	pq := &chPriorityQueue{{node: u, d: 0}}
	heap.Init(pq)

	settled := 0
	maxSettled := 50 // Nach 50 geprüften Nachbarn hören wir auf, damit es fix geht.

	for pq.Len() > 0 && settled < maxSettled {
		top := heap.Pop(pq).(*chItem)
		curr := top.node
		if top.d > maxWeight {
			break // Schon länger als der Weg über v -> lohnt sich nicht mehr!
		}
		if curr == w {
			return top.d // Zeuge gefunden: Es gibt einen kürzeren Weg ohne v!
		}
		settled++

		for _, edge := range contractOut[curr] {
			nxt := edge.To
			if nxt == v || contracted[nxt] {
				continue // v und bereits weggekürzte Kreuzungen sind tabu.
			}
			nd := top.d + edge.Weight
			if oldD, ok := dist[nxt]; !ok || nd < oldD {
				dist[nxt] = nd
				heap.Push(pq, &chItem{node: nxt, d: nd})
			}
		}
	}

	if d, ok := dist[w]; ok {
		return d
	}
	return math.Inf(1)
}

// Query erledigt Phase 2: Die blitzschnelle bidirektionale "Bergauf-Suche" zwischen Start und Ziel!
func (ch *ContractionHierarchies) Query(start, target graph.NodeID, recordTimelapse bool) *PathResult {
	var mStart runtime.MemStats
	runtime.ReadMemStats(&mStart)
	startTime := time.Now()

	n := len(ch.Graph.Nodes)
	distFwd := make([]float64, n)      // Abstand vom Start (bergauf)
	distBwd := make([]float64, n)      // Abstand vom Ziel (rückwärts bergauf)
	prevFwd := make([]ShortcutEdge, n) // Benutzte Kante/Abkürzung auf dem Hinweg
	prevBwd := make([]ShortcutEdge, n) // Benutzte Kante/Abkürzung auf dem Rückweg
	hasPrevFwd := make([]bool, n)
	hasPrevBwd := make([]bool, n)
	visitedFwd := make([]bool, n)
	visitedBwd := make([]bool, n)

	for i := 0; i < n; i++ {
		distFwd[i] = math.Inf(1)
		distBwd[i] = math.Inf(1)
	}

	distFwd[start] = 0
	distBwd[target] = 0

	pqFwd := NewIndexedPriorityQueue(n)
	pqBwd := NewIndexedPriorityQueue(n)

	pqFwd.Push(start, 0)
	pqBwd.Push(target, 0)

	settledCount := 0
	relaxedCount := 0
	var timelapse []StepEvent

	// Hier speichern wir den besten "Gipfel" (Treffpunkt), an dem sich beide Bergauf-Suchen begegnen.
	bestMeetingNode := graph.NodeID(0)
	minDist := math.Inf(1)

	// Hauptschleife: Abwechselnd einen Schritt bergauf vom Start und einen Schritt bergauf vom Ziel.
	for pqFwd.Len() > 0 || pqBwd.Len() > 0 {
		// --- 1. VORWÄRTSSCHRITT (nur entlang UpEdges = zu immer wichtigeren Kreuzungen) ---
		if pqFwd.Len() > 0 {
			u, d := pqFwd.Pop()
			if !visitedFwd[u] {
				visitedFwd[u] = true
				settledCount++

				if recordTimelapse {
					uNode := ch.Graph.Nodes[u]
					timelapse = append(timelapse, StepEvent{
						Step:   settledCount,
						NodeID: u,
						Lat:    uNode.Lat,
						Lon:    uNode.Lon,
						Type:   "settled",
						Dist:   d,
					})
				}

				// Wenn die Rückwärtssuche auch schon auf diesem Gipfel u war -> Gesamtweg prüfen!
				if visitedBwd[u] {
					total := distFwd[u] + distBwd[u]
					if total < minDist {
						minDist = total
						bestMeetingNode = u
					}
				}

				for _, edge := range ch.UpEdges[u] {
					relaxedCount++
					v := edge.To
					if visitedFwd[v] {
						continue
					}
					newDist := distFwd[u] + edge.Weight
					if newDist < distFwd[v] {
						distFwd[v] = newDist
						prevFwd[v] = edge
						hasPrevFwd[v] = true
						if pqFwd.Contains(v) {
							pqFwd.DecreaseKey(v, newDist)
						} else {
							pqFwd.Push(v, newDist)
						}
						// Treffpunkt-Kandidat sofort prüfen
						if !math.IsInf(distBwd[v], 1) {
							total := newDist + distBwd[v]
							if total < minDist {
								minDist = total
								bestMeetingNode = v
							}
						}
					}
				}
			}
		}

		// --- 2. RÜCKWÄRTSSCHRITT (nur entlang DownEdges = vom Ziel rückwärts zu wichtigeren Kreuzungen) ---
		if pqBwd.Len() > 0 {
			u, d := pqBwd.Pop()
			if !visitedBwd[u] {
				visitedBwd[u] = true
				settledCount++

				if recordTimelapse {
					uNode := ch.Graph.Nodes[u]
					timelapse = append(timelapse, StepEvent{
						Step:   settledCount,
						NodeID: u,
						Lat:    uNode.Lat,
						Lon:    uNode.Lon,
						Type:   "settled",
						Dist:   d,
					})
				}

				if visitedFwd[u] {
					total := distFwd[u] + distBwd[u]
					if total < minDist {
						minDist = total
						bestMeetingNode = u
					}
				}

				for _, edge := range ch.DownEdges[u] {
					relaxedCount++
					v := edge.From
					if visitedBwd[v] {
						continue
					}
					newDist := distBwd[u] + edge.Weight
					if newDist < distBwd[v] {
						distBwd[v] = newDist
						prevBwd[v] = edge
						hasPrevBwd[v] = true
						if pqBwd.Contains(v) {
							pqBwd.DecreaseKey(v, newDist)
						} else {
							pqBwd.Push(v, newDist)
						}
						// Treffpunkt-Kandidat sofort prüfen
						if !math.IsInf(distFwd[v], 1) {
							total := distFwd[v] + newDist
							if total < minDist {
								minDist = total
								bestMeetingNode = v
							}
						}
					}
				}
			}
		}

		// Abbruchbedingung: Wenn beide Warteschlangen nur noch Strecken haben, die länger
		// sind als unsere bisher beste Gesamtroute (minDist), sind wir garantiert fertig!
		topFwd := math.Inf(1)
		if pqFwd.Len() > 0 {
			_, topFwd = pqFwd.Peek()
		}
		topBwd := math.Inf(1)
		if pqBwd.Len() > 0 {
			_, topBwd = pqBwd.Peek()
		}
		if topFwd >= minDist && topBwd >= minDist {
			break
		}
	}

	duration := time.Since(startTime)
	var mEnd runtime.MemStats
	runtime.ReadMemStats(&mEnd)

	found := !math.IsInf(minDist, 1)

	result := &PathResult{
		Algorithm:           "Contraction Hierarchies (CH)",
		Found:               found,
		ExecutionTimeNs:     duration.Nanoseconds(),
		ExecutionTimeMs:     float64(duration.Nanoseconds()) / 1e6,
		SettledNodes:        settledCount,
		RelaxedEdges:        relaxedCount,
		Optimal:             true,
		OptimalityRatio:     1.0,
		PreprocessingTimeNs: ch.PreprocTime.Nanoseconds(),
		MemoryAllocBytes:    mEnd.TotalAlloc - mStart.TotalAlloc,
		TimelapseEvents:     timelapse,
	}

	// Jetzt müssen wir den Weg zusammensetzen UND alle künstlichen Abkürzungen (Shortcuts)
	// wieder in die echten Straßen darunter "entpacken"!
	if found {
		result.TotalDistance = minDist

		// 1. Alle benutzten Kanten vom Gipfel (bestMeetingNode) rückwärts zum Start einsammeln.
		var fwdEdges []ShortcutEdge
		curr := bestMeetingNode
		visitedFwdCheck := make(map[graph.NodeID]bool)
		for curr != start {
			if visitedFwdCheck[curr] || !hasPrevFwd[curr] {
				break
			}
			visitedFwdCheck[curr] = true
			e := prevFwd[curr]
			fwdEdges = append(fwdEdges, e)
			curr = e.From
		}

		// Reihenfolge umdrehen (Start -> ... -> bestMeetingNode).
		for i, j := 0, len(fwdEdges)-1; i < j; i, j = i+1, j-1 {
			fwdEdges[i], fwdEdges[j] = fwdEdges[j], fwdEdges[i]
		}

		// Jede Kante/Abkürzung der ersten Hälfte in echte Straßen entpacken.
		fullPath := []graph.NodeID{start}
		for _, e := range fwdEdges {
			ch.unpackForward(e.From, e.To, &fullPath, 0)
		}

		// 2. Zweite Hälfte (bestMeetingNode -> Ziel) ebenfalls Kante für Kante entpacken.
		curr = bestMeetingNode
		visitedBwdCheck := make(map[graph.NodeID]bool)
		for curr != target {
			if visitedBwdCheck[curr] || !hasPrevBwd[curr] {
				break
			}
			visitedBwdCheck[curr] = true
			e := prevBwd[curr]
			ch.unpackForward(e.From, e.To, &fullPath, 0)
			curr = e.To
		}

		// 3. Doppelte aufeinanderfolgende Kreuzungen entfernen.
		cleanedPath := make([]graph.NodeID, 0, len(fullPath))
		for _, id := range fullPath {
			if len(cleanedPath) == 0 || cleanedPath[len(cleanedPath)-1] != id {
				cleanedPath = append(cleanedPath, id)
			}
		}

		if len(cleanedPath) >= 2 && cleanedPath[0] == start && cleanedPath[len(cleanedPath)-1] == target {
			result.Path = cleanedPath
			totalDist, totalTime, avgSpeed, streets := ch.Graph.ComputePathMetrics(cleanedPath)
			result.TotalDistance = totalDist
			result.TravelTimeS = totalTime
			result.AvgSpeedKmh = avgSpeed
			result.CostMetric = ch.Graph.CostMetric
			result.StreetNames = streets

			coords := make([][2]float64, len(cleanedPath))
			for i, id := range cleanedPath {
				n := ch.Graph.Nodes[id]
				coords[i] = [2]float64{n.Lat, n.Lon}
			}
			result.Coordinates = coords
		} else if start == target && len(cleanedPath) == 1 && cleanedPath[0] == start {
			result.Path = cleanedPath
			coords := [][2]float64{{ch.Graph.Nodes[start].Lat, ch.Graph.Nodes[start].Lon}}
			result.Coordinates = coords
		} else {
			result.Found = false
			result.Path = nil
			result.Coordinates = nil
		}
	}

	return result
}

// unpackForward packt eine Abkürzung (u -> w) wie eine Matroschka-Puppe wieder aus:
// Wenn (u -> w) ein Shortcut über die Mittel-Kreuzung "mid" war, packen wir erst (u -> mid)
// und dann (mid -> w) aus – so lange, bis nur noch echte Straßen übrig sind!
func (ch *ContractionHierarchies) unpackForward(u, w graph.NodeID, out *[]graph.NodeID, depth int) {
	if depth > 50000 {
		*out = append(*out, w)
		return
	}
	key := (uint64(u) << 32) | uint64(w)
	if mid, isSc := ch.Shortcuts[key]; isSc && mid != 0 && mid != u && mid != w {
		ch.unpackForward(u, mid, out, depth+1)
		ch.unpackForward(mid, w, out, depth+1)
	} else {
		*out = append(*out, w)
	}
}

// Kleine Hilfs-Warteschlange (Min-Heap) für die Vorberechnung und die Zeugen-Suche.
type chItem struct {
	node graph.NodeID
	d    float64
}
type chPriorityQueue []*chItem

func (pq chPriorityQueue) Len() int           { return len(pq) }
func (pq chPriorityQueue) Less(i, j int) bool { return pq[i].d < pq[j].d }
func (pq chPriorityQueue) Swap(i, j int)      { pq[i], pq[j] = pq[j], pq[i] }
func (pq *chPriorityQueue) Push(x any)        { *pq = append(*pq, x.(*chItem)) }
func (pq *chPriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}
