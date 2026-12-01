package main

import (
	"fmt"
	"math"
)

// ============================================================================
// 04. BIDIREKTIONALER A* (Minimalversion zum Präsentieren)
// ============================================================================
// Grundidee: Das Beste aus zwei Welten!
//   - Suche F läuft vom Start mit Kompass in Richtung Ziel.
//   - Suche B läuft vom Ziel mit Kompass in Richtung Start.
//
// Dadurch entstehen zwei schlanke Suchstrahlen, die sich in der Mitte treffen.
// Abbruchbedingung: Sobald BEIDE Seiten keinen Weg mehr versprechen, der
// kürzer ist als der bisher beste Treffpunkt, haben wir den optimalen Weg!
// ============================================================================

type Punkt struct{ X, Y float64 }

type Kante struct {
	Nachbar string
	Laenge  float64
}

func luftlinie(a, b Punkt) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y) // Kurzform für Wurzel(dx² + dy²)
}

func kleinsterF(f map[string]float64, besucht map[string]bool) (string, float64) {
	bester := ""
	minVal := math.Inf(1)
	for ort, val := range f {
		if !besucht[ort] && val < minVal {
			minVal = val
			bester = ort
		}
	}
	return bester, minVal
}

// BidirektionalerAStar lässt zwei A*-Suchen mit Kompass aufeinander zulaufen.
func BidirektionalerAStar(graph map[string][]Kante, pos map[string]Punkt, start, ziel string) ([]string, float64) {
	gF, gB := map[string]float64{}, map[string]float64{} // Echte bisherige Strecken
	fF, fB := map[string]float64{}, map[string]float64{} // Schätzwerte f = g + Luftlinie
	prevF, prevB := map[string]string{}, map[string]string{}
	besuchtF, besuchtB := map[string]bool{}, map[string]bool{}

	for ort := range graph {
		gF[ort], gB[ort] = math.Inf(1), math.Inf(1)
		fF[ort], fB[ort] = math.Inf(1), math.Inf(1)
	}
	gF[start], fF[start] = 0, luftlinie(pos[start], pos[ziel])
	gB[ziel], fB[ziel] = 0, luftlinie(pos[ziel], pos[start])

	besteDist := math.Inf(1)
	treffpunkt := ""

	for {
		uF, minF := kleinsterF(fF, besuchtF)
		uB, minB := kleinsterF(fB, besuchtB)
		if uF == "" || uB == "" {
			break
		}

		// Abbruch: Keine der beiden Seiten kann den bisherigen Bestwert noch unterbieten.
		if minF >= besteDist && minB >= besteDist {
			break
		}

		if minF <= minB {
			// --- Vorwärtsschritt (Kompass zeigt zum ZIEL) ---
			besuchtF[uF] = true
			for _, k := range graph[uF] {
				neuG := gF[uF] + k.Laenge
				if neuG < gF[k.Nachbar] {
					gF[k.Nachbar] = neuG
					fF[k.Nachbar] = neuG + luftlinie(pos[k.Nachbar], pos[ziel])
					prevF[k.Nachbar] = uF
				}
				if gF[k.Nachbar]+gB[k.Nachbar] < besteDist {
					besteDist = gF[k.Nachbar] + gB[k.Nachbar]
					treffpunkt = k.Nachbar
				}
			}
		} else {
			// --- Rückwärtsschritt (Kompass zeigt zum START) ---
			besuchtB[uB] = true
			for _, k := range graph[uB] {
				neuG := gB[uB] + k.Laenge
				if neuG < gB[k.Nachbar] {
					gB[k.Nachbar] = neuG
					fB[k.Nachbar] = neuG + luftlinie(pos[k.Nachbar], pos[start])
					prevB[k.Nachbar] = uB
				}
				if gF[k.Nachbar]+gB[k.Nachbar] < besteDist {
					besteDist = gF[k.Nachbar] + gB[k.Nachbar]
					treffpunkt = k.Nachbar
				}
			}
		}
	}

	if treffpunkt == "" {
		return nil, math.Inf(1)
	}

	// Beide Hälften am Treffpunkt verbinden: Start -> Treffpunkt -> Ziel.
	weg := []string{}
	for ort := treffpunkt; ort != ""; ort = prevF[ort] {
		weg = append([]string{ort}, weg...)
		if ort == start {
			break
		}
	}
	for ort := prevB[treffpunkt]; ort != ""; ort = prevB[ort] {
		weg = append(weg, ort)
		if ort == ziel {
			break
		}
	}
	return weg, besteDist
}

func main() {
	pos := map[string]Punkt{
		"A": {0, 0}, "B": {2, 1}, "C": {1, 3}, "D": {4, 2}, "E": {6, 1},
	}
	graph := map[string][]Kante{
		"A": {{Nachbar: "B", Laenge: 2.3}, {Nachbar: "C", Laenge: 3.2}},
		"B": {{Nachbar: "A", Laenge: 2.3}, {Nachbar: "D", Laenge: 2.3}},
		"C": {{Nachbar: "A", Laenge: 3.2}, {Nachbar: "D", Laenge: 3.2}},
		"D": {{Nachbar: "B", Laenge: 2.3}, {Nachbar: "C", Laenge: 3.2}, {Nachbar: "E", Laenge: 2.3}},
		"E": {{Nachbar: "D", Laenge: 2.3}},
	}

	weg, laenge := BidirektionalerAStar(graph, pos, "A", "E")
	fmt.Printf("Bidirektionaler A*: Weg = %v, Länge = %.1f\n", weg, laenge)
}
