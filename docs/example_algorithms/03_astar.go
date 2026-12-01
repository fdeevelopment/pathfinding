package main

import (
	"fmt"
	"math"
)

// ============================================================================
// 03. STANDARD A*-ALGORITHMUS ("A-Stern" – Minimalversion zum Präsentieren)
// ============================================================================
// Grundidee: Dijkstra mit Kompass!
// Jeder Ort bekommt eine geschätzte Gesamtlänge f(x):
//
//     f(x) = g(x) + h(x)
//
// - g(x): Echte Strecke, die wir vom Start bis x schon gelaufen sind.
// - h(x): Geschätzte Reststrecke von x bis zum Ziel (Luftlinie per Pythagoras).
//
// Weil die Luftlinie den echten Weg nie überschätzt, lenkt A* die Suche direkt
// Richtung Ziel und findet trotzdem GARANTIERT den kürzesten Weg!
// ============================================================================

type Punkt struct{ X, Y float64 }

type Kante struct {
	Nachbar string
	Laenge  float64
}

// luftlinie ist unser Kompass (Heuristik h): Abstand per Satz des Pythagoras.
func luftlinie(a, b Punkt) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// AStar sucht mit Hilfe der Luftlinie gezielt den kürzesten Weg von "start" nach "ziel".
func AStar(graph map[string][]Kante, pos map[string]Punkt, start, ziel string) ([]string, float64) {
	g := map[string]float64{} // Echte bisherige Strecke vom Start
	f := map[string]float64{} // Geschätzte Gesamtstrecke: f = g + Luftlinie
	vorgaenger := map[string]string{}
	besucht := map[string]bool{}

	for ort := range graph {
		g[ort] = math.Inf(1)
		f[ort] = math.Inf(1)
	}
	g[start] = 0
	f[start] = luftlinie(pos[start], pos[ziel])

	for {
		// Unterschied zu Dijkstra: Wir wählen den Ort mit dem kleinsten f-Wert (nicht nur g)!
		aktuell := ""
		kleinstesF := math.Inf(1)
		for ort, fWert := range f {
			if !besucht[ort] && fWert < kleinstesF {
				kleinstesF = fWert
				aktuell = ort
			}
		}

		if aktuell == "" || aktuell == ziel {
			break
		}
		besucht[aktuell] = true

		// Alle Nachbarn prüfen und deren f-Wert aktualisieren.
		for _, k := range graph[aktuell] {
			neuesG := g[aktuell] + k.Laenge
			if neuesG < g[k.Nachbar] {
				g[k.Nachbar] = neuesG
				// Die A*-Formel: echte Strecke + Luftlinie zum Ziel
				f[k.Nachbar] = neuesG + luftlinie(pos[k.Nachbar], pos[ziel])
				vorgaenger[k.Nachbar] = aktuell
			}
		}
	}

	// Weg vom Ziel rückwärts zusammensetzen.
	weg := []string{}
	for ort := ziel; ort != ""; ort = vorgaenger[ort] {
		weg = append([]string{ort}, weg...)
		if ort == start {
			return weg, g[ziel]
		}
	}
	return nil, math.Inf(1)
}

func main() {
	// Positionen (x, y) der Orte auf einer kleinen Karte
	pos := map[string]Punkt{
		"A": {0, 0},
		"B": {2, 1},
		"C": {1, 3},
		"D": {4, 2},
		"E": {6, 1},
	}
	graph := map[string][]Kante{
		"A": {{Nachbar: "B", Laenge: 2.3}, {Nachbar: "C", Laenge: 3.2}},
		"B": {{Nachbar: "A", Laenge: 2.3}, {Nachbar: "D", Laenge: 2.3}},
		"C": {{Nachbar: "A", Laenge: 3.2}, {Nachbar: "D", Laenge: 3.2}},
		"D": {{Nachbar: "B", Laenge: 2.3}, {Nachbar: "C", Laenge: 3.2}, {Nachbar: "E", Laenge: 2.3}},
		"E": {{Nachbar: "D", Laenge: 2.3}},
	}

	weg, laenge := AStar(graph, pos, "A", "E")
	fmt.Printf("Standard A*: Weg = %v, Länge = %.1f\n", weg, laenge)
}
