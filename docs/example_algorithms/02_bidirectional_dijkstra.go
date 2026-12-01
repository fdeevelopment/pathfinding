package main

import (
	"fmt"
	"math"
)

// ============================================================================
// 02. BIDIREKTIONALER DIJKSTRA (Minimalversion zum Präsentieren)
// ============================================================================
// Grundidee: Statt einem großen Suchkreis vom Start laufen ZWEI kleine
// Suchkreise gleichzeitig aufeinander zu:
//   - Vorwärtssuche (F): startet am Start
//   - Rückwärtssuche (B): startet am Ziel
//
// Warum schneller? Zwei halb so große Kreise haben zusammen nur die HALBE
// Fläche eines großen Kreises -> man muss viel weniger Orte prüfen!
// ============================================================================

type Kante struct {
	Nachbar string
	Laenge  float64
}

// Hilfsfunktion: Sucht den unbesuchten Ort mit der kleinsten Distanz in einer Tabelle.
func kleinsterUnbesuchter(dist map[string]float64, besucht map[string]bool) (string, float64) {
	besterOrt := ""
	minDist := math.Inf(1)
	for ort, d := range dist {
		if !besucht[ort] && d < minDist {
			minDist = d
			besterOrt = ort
		}
	}
	return besterOrt, minDist
}

// BidirektionalerDijkstra sucht gleichzeitig von "start" und von "ziel".
func BidirektionalerDijkstra(graph map[string][]Kante, start, ziel string) ([]string, float64) {
	// Doppelte Buchführung: einmal für Vorwärts (F) und einmal für Rückwärts (B).
	distF, distB := map[string]float64{}, map[string]float64{}
	prevF, prevB := map[string]string{}, map[string]string{}
	besuchtF, besuchtB := map[string]bool{}, map[string]bool{}

	for ort := range graph {
		distF[ort] = math.Inf(1)
		distB[ort] = math.Inf(1)
	}
	distF[start] = 0
	distB[ziel] = 0

	besteGesamtDist := math.Inf(1) // Kürzeste bisher gefundene Verbindung beider Seiten
	treffpunkt := ""               // Ort, an dem sich beide Suchen am besten treffen

	for {
		uF, minF := kleinsterUnbesuchter(distF, besuchtF)
		uB, minB := kleinsterUnbesuchter(distB, besuchtB)
		if uF == "" || uB == "" {
			break
		}

		// ABBRUCHBEDINGUNG: Wenn die beiden kleinsten offenen Radien zusammen schon
		// länger sind als unser bester Treffer, kann kein kürzerer Weg mehr kommen!
		if minF+minB >= besteGesamtDist {
			break
		}

		// Immer dort einen Schritt machen, wo der kleinere Suchkreis ist.
		if minF <= minB {
			// --- Vorwärtsschritt (vom Start) ---
			besuchtF[uF] = true
			for _, k := range graph[uF] {
				neu := distF[uF] + k.Laenge
				if neu < distF[k.Nachbar] {
					distF[k.Nachbar] = neu
					prevF[k.Nachbar] = uF
				}
				// Hat die Rückwärtssuche diesen Nachbarn auch schon erreicht? -> Treffpunkt prüfen!
				if distF[k.Nachbar]+distB[k.Nachbar] < besteGesamtDist {
					besteGesamtDist = distF[k.Nachbar] + distB[k.Nachbar]
					treffpunkt = k.Nachbar
				}
			}
		} else {
			// --- Rückwärtsschritt (vom Ziel) ---
			besuchtB[uB] = true
			for _, k := range graph[uB] {
				neu := distB[uB] + k.Laenge
				if neu < distB[k.Nachbar] {
					distB[k.Nachbar] = neu
					prevB[k.Nachbar] = uB
				}
				// Hat die Vorwärtssuche diesen Nachbarn auch schon erreicht? -> Treffpunkt prüfen!
				if distF[k.Nachbar]+distB[k.Nachbar] < besteGesamtDist {
					besteGesamtDist = distF[k.Nachbar] + distB[k.Nachbar]
					treffpunkt = k.Nachbar
				}
			}
		}
	}

	if treffpunkt == "" {
		return nil, math.Inf(1)
	}

	// Beide Hälften am Treffpunkt zusammenkleben:
	// 1. Hälfte: Start -> ... -> Treffpunkt
	weg := []string{}
	for ort := treffpunkt; ort != ""; ort = prevF[ort] {
		weg = append([]string{ort}, weg...)
		if ort == start {
			break
		}
	}
	// 2. Hälfte: Treffpunkt -> ... -> Ziel
	for ort := prevB[treffpunkt]; ort != ""; ort = prevB[ort] {
		weg = append(weg, ort)
		if ort == ziel {
			break
		}
	}
	return weg, besteGesamtDist
}

func main() {
	// Ungerichtetes Mini-Straßennetz (alle Straßen in beide Richtungen befahrbar)
	graph := map[string][]Kante{
		"A": {{Nachbar: "B", Laenge: 2}, {Nachbar: "C", Laenge: 5}},
		"B": {{Nachbar: "A", Laenge: 2}, {Nachbar: "C", Laenge: 1}, {Nachbar: "D", Laenge: 6}},
		"C": {{Nachbar: "A", Laenge: 5}, {Nachbar: "B", Laenge: 1}, {Nachbar: "D", Laenge: 2}, {Nachbar: "E", Laenge: 7}},
		"D": {{Nachbar: "B", Laenge: 6}, {Nachbar: "C", Laenge: 2}, {Nachbar: "E", Laenge: 1}},
		"E": {{Nachbar: "C", Laenge: 7}, {Nachbar: "D", Laenge: 1}},
	}

	weg, laenge := BidirektionalerDijkstra(graph, "A", "E")
	fmt.Printf("Bidirektionaler Dijkstra: Weg = %v, Länge = %.1f\n", weg, laenge)
}
