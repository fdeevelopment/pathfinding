package main

import (
	"fmt"
	"math"
)

// ============================================================================
// 05. WEIGHTED A* ("Ungeduldiger A*" – Minimalversion zum Präsentieren)
// ============================================================================
// Grundidee: Fast 100 % identisch mit Standard A* – bis auf EINEN Faktor w > 1:
//
//     f(x) = g(x) + w * h(x)      (z. B. w = 2.5)
//
// Effekt: Der Kompass (h) wird viel wichtiger genommen als die bisherige Strecke (g).
// - Vorteil: Rennt wie ein Laserstrahl Richtung Ziel -> extrem schnell!
// - Nachteil: Übersieht manchmal eine etwas kürzere Route, ist aber garantiert
//             höchstens w-mal so lang wie das Optimum ("Bounded Suboptimal").
// ============================================================================

type Punkt struct{ X, Y float64 }

type Kante struct {
	Nachbar string
	Laenge  float64
}

func luftlinie(a, b Punkt) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y)
}

// WeightedAStar sucht mit einstellbarem Ungedulds-Faktor "w" (w = 1.0 ist normaler A*).
func WeightedAStar(graph map[string][]Kante, pos map[string]Punkt, start, ziel string, w float64) ([]string, float64, int) {
	g := map[string]float64{}
	f := map[string]float64{}
	vorgaenger := map[string]string{}
	besucht := map[string]bool{}

	for ort := range graph {
		g[ort], f[ort] = math.Inf(1), math.Inf(1)
	}
	g[start] = 0
	f[start] = w * luftlinie(pos[start], pos[ziel])

	gepruefteOrte := 0

	for {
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
		gepruefteOrte++

		for _, k := range graph[aktuell] {
			neuesG := g[aktuell] + k.Laenge
			if neuesG < g[k.Nachbar] {
				g[k.Nachbar] = neuesG
				// >>> HIER PASSIERT DIE MAGIE: Luftlinie mal Gewicht w! <<<
				f[k.Nachbar] = neuesG + w*luftlinie(pos[k.Nachbar], pos[ziel])
				vorgaenger[k.Nachbar] = aktuell
			}
		}
	}

	weg := []string{}
	for ort := ziel; ort != ""; ort = vorgaenger[ort] {
		weg = append([]string{ort}, weg...)
		if ort == start {
			return weg, g[ziel], gepruefteOrte
		}
	}
	return nil, math.Inf(1), gepruefteOrte
}

func main() {
	// Kleines Beispiel, bei dem ein schneller Umweg (oben) kürzer ist als die holprige Abkürzung (unten):
	pos := map[string]Punkt{
		"A": {0, 0},
		"B": {3, 0}, // Liegt genau auf der Luftlinie, hat aber eine teure Straße nach E
		"C": {1, 2}, // Kleiner Schlenker nach oben, dafür insgesamt kürzer
		"D": {4, 2},
		"E": {5, 0},
	}
	graph := map[string][]Kante{
		"A": {{Nachbar: "B", Laenge: 3.0}, {Nachbar: "C", Laenge: 2.3}},
		"B": {{Nachbar: "E", Laenge: 6.0}}, // z. B. Stau oder Baustelle (Kosten = 6)
		"C": {{Nachbar: "D", Laenge: 3.0}},
		"D": {{Nachbar: "E", Laenge: 2.3}},
		"E": {},
	}

	wegOpt, langOpt, schritteOpt := WeightedAStar(graph, pos, "A", "E", 1.0)
	wegFast, langFast, schritteFast := WeightedAStar(graph, pos, "A", "E", 2.5)

	fmt.Printf("Standard A* (w=1.0): Weg = %v, Länge = %.1f (geprüfte Orte: %d)\n", wegOpt, langOpt, schritteOpt)
	fmt.Printf("Weighted A* (w=2.5): Weg = %v, Länge = %.1f (geprüfte Orte: %d)\n", wegFast, langFast, schritteFast)
}
