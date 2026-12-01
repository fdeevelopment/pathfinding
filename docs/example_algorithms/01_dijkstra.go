package main

import (
	"fmt"
	"math"
)

// ============================================================================
// 01. DIJKSTRA-ALGORITHMUS (minimal)
// ============================================================================
// Grundidee: Wie eine Wasserwelle, die vom Start in ALLE Richtungen fließt.
// Wir schauen uns immer die noch unbesuchte Kreuzung an, die aktuell die
// kleinste bekannte Entfernung vom Start hat.
//
// Merksatz: Garantiert immer den kürzesten Weg – schaut aber auch in falsche
// Richtungen, weil er keinen Kompass hat.
// ============================================================================

// Kante beschreibt eine Straße zu einem Nachbarort mit einer bestimmten Länge.
type Kante struct {
	Nachbar string
	Laenge  float64
}

// Dijkstra sucht den kürzesten Weg von "start" nach "ziel" im Straßennetz "graph".
func Dijkstra(graph map[string][]Kante, start, ziel string) ([]string, float64) {
	// 1. Vorbereitung: Alle Entfernungen starten auf "unendlich" (noch unbekannt).
	dist := map[string]float64{}
	vorgaenger := map[string]string{} // Merkt sich den Rückweg ("Brotkrumen")
	besucht := map[string]bool{}      // Schon endgültig abgehakte Orte

	for ort := range graph {
		dist[ort] = math.Inf(1)
	}
	dist[start] = 0 // Entfernung vom Start zu sich selbst ist 0.

	// 2. Hauptschleife: Solange noch unbesuchte Orte erreichbar sind...
	for {
		// Den unbesuchten Ort mit der aktuell kleinsten Entfernung wählen.
		aktuell := ""
		kleinsteDist := math.Inf(1)
		for ort, d := range dist {
			if !besucht[ort] && d < kleinsteDist {
				kleinsteDist = d
				aktuell = ort
			}
		}

		// Kein erreichbarer Ort mehr übrig oder Ziel erreicht -> fertig!
		if aktuell == "" || aktuell == ziel {
			break
		}
		besucht[aktuell] = true // Kürzester Weg bis "aktuell" steht jetzt fest!

		// 3. Alle Straßen prüfen, die von "aktuell" wegführen ("Relaxieren").
		for _, kante := range graph[aktuell] {
			neuerWeg := dist[aktuell] + kante.Laenge
			if neuerWeg < dist[kante.Nachbar] {
				dist[kante.Nachbar] = neuerWeg      // Neue Bestzeit speichern
				vorgaenger[kante.Nachbar] = aktuell // Merken, woher wir kamen
			}
		}
	}

	// 4. Weg vom Ziel rückwärts über die Vorgänger bis zum Start einsammeln.
	return wegZusammensetzen(vorgaenger, start, ziel), dist[ziel]
}

// Hilfsfunktion: Läuft die "Brotkrumen" rückwärts ab und dreht den Weg um.
func wegZusammensetzen(vorgaenger map[string]string, start, ziel string) []string {
	weg := []string{}
	for ort := ziel; ort != ""; ort = vorgaenger[ort] {
		weg = append([]string{ort}, weg...)
		if ort == start {
			return weg
		}
	}
	return nil // Kein Weg gefunden
}

func main() {
	// Kleines Beispiel-Straßennetz (5 Orte: A bis E)
	graph := map[string][]Kante{
		"A": {{Nachbar: "B", Laenge: 2}, {Nachbar: "C", Laenge: 5}},
		"B": {{Nachbar: "A", Laenge: 2}, {Nachbar: "C", Laenge: 1}, {Nachbar: "D", Laenge: 6}},
		"C": {{Nachbar: "A", Laenge: 5}, {Nachbar: "B", Laenge: 1}, {Nachbar: "D", Laenge: 2}, {Nachbar: "E", Laenge: 7}},
		"D": {{Nachbar: "B", Laenge: 6}, {Nachbar: "C", Laenge: 2}, {Nachbar: "E", Laenge: 1}},
		"E": {{Nachbar: "C", Laenge: 7}, {Nachbar: "D", Laenge: 1}},
	}

	weg, laenge := Dijkstra(graph, "A", "E")
	fmt.Printf("Dijkstra: Weg = %v, Länge = %.1f\n", weg, laenge)
}
