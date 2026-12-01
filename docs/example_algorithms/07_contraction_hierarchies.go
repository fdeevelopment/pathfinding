package main

import (
	"fmt"
	"math"
)

// ============================================================================
// 07. CONTRACTION HIERARCHIES / CH (Minimalversion zum Präsentieren)
// ============================================================================
// Grundidee: Das "Autobahn-Prinzip" moderner Navigationssysteme in 2 Phasen!
//
// PHASE 1 (Vorberechnung – einmalig vorab):
//   Jede Kreuzung bekommt einen Rang (Wichtigkeit). Unwichtige Kreuzungen
//   werden der Reihe nach "weggekürzt". Wenn der kürzeste Weg von A nach C
//   über eine weggekürzte Kreuzung B führte, fügen wir eine künstliche
//   Abkürzung (Shortcut A -> C) ein und merken uns B in der Mitte!
//
// PHASE 2 (Superschnelle Suche):
//   Wir suchen von Start und Ziel gleichzeitig – aber BEIDE dürfen nur noch
//   "bergauf" zu immer wichtigeren Kreuzungen (höherer Rang) laufen!
//   Wo sie sich oben treffen, ist der kürzeste Weg gefunden. Am Ende werden
//   die benutzten Abkürzungen (Shortcuts) einfach wieder in echte Straßen
//   "entpackt".
// ============================================================================

type Kante struct {
	Nachbar string
	Laenge  float64
}

type Paar struct{ Von, Nach string }

type CHNetz struct {
	Rang      map[string]int    // Wichtigkeit jeder Kreuzung (höher = wichtiger)
	Bergauf   map[string][]Kante // Nur Kanten zu HÖHEREM Rang (für Vorwärts- & Rückwärtssuche)
	Shortcuts map[Paar]string   // Merkzettel: Shortcut (u -> w) überspringt Mittel-Kreuzung "mid"
}

// PHASE 1: Kreuzungen in vorgegebener Reihenfolge (unwichtig -> wichtig) wegkürzen.
func VorberechnenCH(original map[string][]Kante, reihenfolge []string) *CHNetz {
	// Kopie des Straßennetzes anlegen, in die wir unsere Shortcuts einfügen.
	netz := map[string]map[string]float64{}
	for u, kanten := range original {
		netz[u] = map[string]float64{}
		for _, k := range kanten {
			netz[u][k.Nachbar] = k.Laenge
		}
	}

	rang := map[string]int{}
	weggekuerzt := map[string]bool{}
	shortcuts := map[Paar]string{}

	// Unwichtige Kreuzungen eine nach der anderen wegkürzen ("kontrahieren").
	for r, v := range reihenfolge {
		rang[v] = r
		weggekuerzt[v] = true

		// Alle noch aktiven Nachbarn von v sammeln.
		nachbarn := []string{}
		for nb := range netz[v] {
			if !weggekuerzt[nb] {
				nachbarn = append(nachbarn, nb)
			}
		}

		// Für jedes Nachbarpaar (u, w): Falls u -> v -> w kürzer ist als die bisherige
		// Direktverbindung u -> w, legen wir eine Abkürzung (Shortcut) u <-> w an!
		for i := 0; i < len(nachbarn); i++ {
			for j := i + 1; j < len(nachbarn); j++ {
				u, w := nachbarn[i], nachbarn[j]
				kostenUeberV := netz[u][v] + netz[v][w]

				bisher, existiert := netz[u][w]
				if !existiert || kostenUeberV < bisher {
					netz[u][w] = kostenUeberV
					netz[w][u] = kostenUeberV
					shortcuts[Paar{u, w}] = v // Merken: zwischen u und w lag v!
					shortcuts[Paar{w, u}] = v
				}
			}
		}
	}

	// Nur Kanten behalten, die "bergauf" führen (von niedrigerem zu höherem Rang).
	bergauf := map[string][]Kante{}
	for u, ziele := range netz {
		for w, laenge := range ziele {
			if rang[u] < rang[w] {
				bergauf[u] = append(bergauf[u], Kante{Nachbar: w, Laenge: laenge})
			}
		}
	}

	return &CHNetz{Rang: rang, Bergauf: bergauf, Shortcuts: shortcuts}
}

// Hilfsfunktion für Phase 2: Ein kleiner Dijkstra, der NUR bergauf (über Bergauf-Kanten) läuft!
func sucheBergauf(ch *CHNetz, start string) (map[string]float64, map[string]string) {
	dist := map[string]float64{start: 0}
	prev := map[string]string{}
	besucht := map[string]bool{}

	for {
		u := ""
		minD := math.Inf(1)
		for ort, d := range dist {
			if !besucht[ort] && d < minD {
				minD = d
				u = ort
			}
		}
		if u == "" {
			break
		}
		besucht[u] = true

		// Weil wir NUR bergauf laufen, besuchen wir nur ganz wenige Knoten!
		for _, k := range ch.Bergauf[u] {
			neu := dist[u] + k.Laenge
			if alt, ok := dist[k.Nachbar]; !ok || neu < alt {
				dist[k.Nachbar] = neu
				prev[k.Nachbar] = u
			}
		}
	}
	return dist, prev
}

// entpacken löst eine Abkürzung (u -> w) wieder in echte Straßen auf (wie eine Matroschka).
func (ch *CHNetz) entpacken(u, w string, weg *[]string) {
	if mitte, istShortcut := ch.Shortcuts[Paar{u, w}]; istShortcut {
		ch.entpacken(u, mitte, weg)
		ch.entpacken(mitte, w, weg)
	} else {
		*weg = append(*weg, w)
	}
}

// PHASE 2: Vom Start bergauf, vom Ziel bergauf, besten Gipfel suchen und Shortcuts entpacken!
func (ch *CHNetz) Abfrage(start, ziel string) ([]string, float64) {
	distF, prevF := sucheBergauf(ch, start) // Vom Start nur bergauf
	distB, prevB := sucheBergauf(ch, ziel)  // Vom Ziel nur bergauf

	// Besten gemeinsamen "Gipfel" (Treffpunkt) finden, den beide Seiten erreicht haben.
	gipfel := ""
	besteDist := math.Inf(1)
	for ort, dF := range distF {
		if dB, ok := distB[ort]; ok && dF+dB < besteDist {
			besteDist = dF + dB
			gipfel = ort
		}
	}
	if gipfel == "" {
		return nil, math.Inf(1)
	}

	// Groben Weg mit Shortcuts zusammensetzen: Start -> ... -> Gipfel -> ... -> Ziel.
	grob := []string{}
	for ort := gipfel; ort != ""; ort = prevF[ort] {
		grob = append([]string{ort}, grob...)
		if ort == start {
			break
		}
	}
	for ort := prevB[gipfel]; ort != ""; ort = prevB[ort] {
		grob = append(grob, ort)
		if ort == ziel {
			break
		}
	}

	// Jetzt alle benutzten Abkürzungen (Shortcuts) in echte Straßen entpacken!
	echterWeg := []string{grob[0]}
	for i := 0; i < len(grob)-1; i++ {
		ch.entpacken(grob[i], grob[i+1], &echterWeg)
	}
	return echterWeg, besteDist
}

func main() {
	// Kleines Straßennetz (A - B - C - D - E)
	graph := map[string][]Kante{
		"A": {{Nachbar: "B", Laenge: 2}},
		"B": {{Nachbar: "A", Laenge: 2}, {Nachbar: "C", Laenge: 3}},
		"C": {{Nachbar: "B", Laenge: 3}, {Nachbar: "D", Laenge: 2}},
		"D": {{Nachbar: "C", Laenge: 2}, {Nachbar: "E", Laenge: 4}},
		"E": {{Nachbar: "D", Laenge: 4}},
	}

	// Reihenfolge zum Wegkürzen: B und D sind unwichtig (niedriger Rang), C ist der "Autobahn-Gipfel".
	ch := VorberechnenCH(graph, []string{"B", "D", "A", "E", "C"})

	weg, laenge := ch.Abfrage("A", "E")
	fmt.Printf("Contraction Hierarchies: Shortcuts = %v\n", ch.Shortcuts)
	fmt.Printf("Entpackter Weg = %v, Länge = %.1f\n", weg, laenge)
}
