package algorithms

import "pathfinding-backend/graph"

// ============================================================================
// GEMEINSAME BAUSTEINE FÜR ALLE WEGEFINDUNGS-ALGORITHMEN
// ============================================================================
// In dieser Datei liegen Hilfsstrukturen, die fast jeder Algorithmus braucht:
// 1. StepEvent: Merkt sich einzelne Suchschritte für die Zeitraffer-Animation.
// 2. PathResult: Das fertige Ergebnis-Paket (Weg, Strecke, Zeit, Statistik).
// 3. IndexedPriorityQueue: Eine schlaue "To-Do-Liste", bei der immer der
//    aktuell vielversprechendste (kürzeste) Ort ganz oben liegt.
// ============================================================================

// StepEvent speichert einen einzelnen Moment der Suche für den Zeitraffer (Timelapse).
// So kann man später auf der Karte zusehen, wie sich die Suche ausbreitet.
type StepEvent struct {
	Step   int          `json:"step"`              // Nummer des Suchschritts
	NodeID graph.NodeID `json:"node_id,omitempty"` // Nummer der Kreuzung (Straßennetz)
	GridX  int          `json:"grid_x,omitempty"`  // X-Koordinate (im 2D-Kästchengitter)
	GridY  int          `json:"grid_y,omitempty"`  // Y-Koordinate (im 2D-Kästchengitter)
	Lat    float64      `json:"lat,omitempty"`     // Geografischer Breitengrad
	Lon    float64      `json:"lon,omitempty"`     // Geografischer Längengrad
	Type   string       `json:"type"`              // Art des Schritts: "settled" (fertig geprüft), "frontier" (neu entdeckt), "path" (Teil des Wegs)
	Dist   float64      `json:"dist"`              // Bisherige Kosten bis zu diesem Punkt
}

// PathResult sammelt alle Ergebnisse eines Algorithmus-Durchlaufs an einem Ort.
// Dieses Paket wird am Ende als JSON an die Webseite geschickt.
type PathResult struct {
	Algorithm           string            `json:"algorithm"`                       // Name des Algorithmus (z. B. "Dijkstra")
	Found               bool              `json:"found"`                           // Wurde überhaupt ein Weg gefunden?
	Path                []graph.NodeID    `json:"path,omitempty"`                  // Liste aller Kreuzungs-IDs vom Start zum Ziel
	GridPath            []graph.GridPoint `json:"grid_path,omitempty"`             // Liste aller Kästchen (nur im 2D-Gitter)
	Coordinates         [][2]float64      `json:"coordinates"`                     // GPS-Koordinaten [Breite, Länge] zum Zeichnen auf der Karte
	StreetNames         []string          `json:"street_names,omitempty"`          // Namen der befahrenen Straßen
	TotalDistance       float64           `json:"total_distance"`                  // Gesamtlänge des Weges in Metern (oder Zellen)
	TravelTimeS         float64           `json:"travel_time_s"`                   // Geschätzte Fahrzeit in Sekunden
	AvgSpeedKmh         float64           `json:"avg_speed_kmh"`                   // Durchschnittsgeschwindigkeit in km/h
	CostMetric          string            `json:"cost_metric,omitempty"`           // Wonach optimiert wurde: "time" (Zeit) oder "distance" (Strecke)
	ExecutionTimeNs     int64             `json:"execution_time_ns"`               // Rechenzeit in Nanosekunden (1 Milliardstel Sekunde)
	ExecutionTimeMs     float64           `json:"execution_time_ms"`               // Rechenzeit in Millisekunden (1 Tausendstel Sekunde)
	SettledNodes        int               `json:"settled_nodes"`                   // Wie viele Orte/Kreuzungen endgültig abgehakt wurden
	RelaxedEdges        int               `json:"relaxed_edges"`                   // Wie viele Straßen/Verbindungen insgesamt geprüft wurden
	Optimal             bool              `json:"optimal"`                         // Garantiert dieser Algorithmus den absolut kürzesten Weg?
	OptimalityRatio     float64           `json:"optimality_ratio"`                // Vergleich zum kürzesten Weg (1.0 = perfekt, 1.1 = 10% länger)
	PreprocessingTimeNs int64             `json:"preprocessing_time_ns,omitempty"` // Zeit für Vorberechnungen (wichtig bei CH)
	MemoryAllocBytes    uint64            `json:"memory_alloc_bytes"`              // Wie viel Arbeitsspeicher (in Bytes) verbraucht wurde
	TimelapseEvents     []StepEvent       `json:"timelapse_events,omitempty"`      // Aufgezeichnete Schritte für das Video / den Player
}

// PQItem ist ein einzelner Zettel in unserer Prioritäts-Warteschlange (To-Do-Liste).
type PQItem struct {
	NodeID   graph.NodeID // Um welche Kreuzung geht es?
	Priority float64      // Wie "wichtig" ist sie? (Kleiner Wert = weiter vorne, z. B. kürzere Distanz)
	Index    int          // An welcher Stelle in der Liste steht dieser Zettel gerade?
}

// IndexedPriorityQueue ist eine superschnelle sortierte Warteschlange (Min-Heap).
// Stell sie dir wie einen Stapel Zettel vor, bei dem die kleinste Zahl IMMER ganz oben liegt.
// Durch die zusätzliche Tabelle "pos" finden wir jeden Ort sofort wieder, wenn wir einen
// noch kürzeren Weg dorthin entdeckt haben und seine Zahl verkleinern wollen.
type IndexedPriorityQueue struct {
	items []*PQItem            // Der eigentliche Baum (als Array gespeichert), kleinster Wert steht bei Index 0
	pos   map[graph.NodeID]int // Nachschlagetabelle: NodeID -> aktuelle Position in "items"
}

// NewIndexedPriorityQueue legt eine neue, leere Prioritäts-Warteschlange an.
func NewIndexedPriorityQueue(capacity int) *IndexedPriorityQueue {
	return &IndexedPriorityQueue{
		items: make([]*PQItem, 0, capacity),
		pos:   make(map[graph.NodeID]int, capacity),
	}
}

// Len verrät, wie viele Orte aktuell noch auf der To-Do-Liste stehen.
func (pq *IndexedPriorityQueue) Len() int {
	return len(pq.items)
}

// Peek schaut nur kurz auf den obersten Eintrag (den mit der kleinsten Zahl),
// ohne ihn von der Liste herunterzunehmen.
func (pq *IndexedPriorityQueue) Peek() (graph.NodeID, float64) {
	if len(pq.items) == 0 {
		return 0, 0
	}
	return pq.items[0].NodeID, pq.items[0].Priority
}

// Push fügt einen neuen Ort mit seiner Priorität (z. B. Distanz) hinzu
// und lässt ihn im Baum so weit nach oben steigen, bis die Ordnung wieder stimmt.
func (pq *IndexedPriorityQueue) Push(id graph.NodeID, priority float64) {
	item := &PQItem{
		NodeID:   id,
		Priority: priority,
		Index:    len(pq.items),
	}
	pq.items = append(pq.items, item)
	pq.pos[id] = item.Index
	pq.up(len(pq.items) - 1)
}

// Pop nimmt den allerbesten Ort (kleinste Priorität, ganz oben bei Index 0) heraus.
// Danach wird der letzte Eintrag nach oben gesetzt und so lange nach unten getauscht,
// bis wieder der zweitbeste ganz oben liegt.
func (pq *IndexedPriorityQueue) Pop() (graph.NodeID, float64) {
	n := len(pq.items)
	if n == 0 {
		return 0, 0
	}
	top := pq.items[0]
	last := pq.items[n-1]
	pq.items[0] = last
	last.Index = 0
	pq.pos[last.NodeID] = 0

	delete(pq.pos, top.NodeID)
	pq.items = pq.items[:n-1]

	if len(pq.items) > 0 {
		pq.down(0)
	}

	return top.NodeID, top.Priority
}

// DecreaseKey aktualisiert einen Ort, der schon auf der Liste steht, wenn wir
// einen kürzeren Weg dorthin gefunden haben. Der Ort rückt dann weiter nach oben.
func (pq *IndexedPriorityQueue) DecreaseKey(id graph.NodeID, newPriority float64) {
	if idx, ok := pq.pos[id]; ok {
		if newPriority < pq.items[idx].Priority {
			pq.items[idx].Priority = newPriority
			pq.up(idx)
		}
	}
}

// Contains prüft blitzschnell, ob ein bestimmter Ort gerade auf der To-Do-Liste steht.
func (pq *IndexedPriorityQueue) Contains(id graph.NodeID) bool {
	_, ok := pq.pos[id]
	return ok
}

// swap vertauscht zwei Einträge in der Warteschlange und merkt sich ihre neuen Positionen.
func (pq *IndexedPriorityQueue) swap(i, j int) {
	pq.items[i], pq.items[j] = pq.items[j], pq.items[i]
	pq.items[i].Index = i
	pq.items[j].Index = j
	pq.pos[pq.items[i].NodeID] = i
	pq.pos[pq.items[j].NodeID] = j
}

// up lässt ein Element im Baum nach oben "blubbern", solange es kleiner als sein Vorgänger ist.
func (pq *IndexedPriorityQueue) up(i int) {
	for i > 0 {
		p := (i - 1) / 2 // Position des "Elternknotens" im Baum
		if pq.items[i].Priority >= pq.items[p].Priority {
			break // Schon an der richtigen Stelle!
		}
		pq.swap(i, p)
		i = p
	}
}

// down lässt ein Element im Baum nach unten "sinken", solange eines seiner beiden Kinder kleiner ist.
func (pq *IndexedPriorityQueue) down(i int) {
	n := len(pq.items)
	for {
		left := 2*i + 1 // Linkes Kind im Baum
		if left >= n {
			break // Keine Kinder mehr vorhanden
		}
		smallest := left
		right := left + 1 // Rechtes Kind im Baum
		if right < n && pq.items[right].Priority < pq.items[left].Priority {
			smallest = right
		}
		if pq.items[i].Priority <= pq.items[smallest].Priority {
			break // Schon kleiner als beide Kinder -> fertig!
		}
		pq.swap(i, smallest)
		i = smallest
	}
}
