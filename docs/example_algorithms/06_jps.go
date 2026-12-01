package main

import (
	"fmt"
	"math"
)

// ============================================================================
// 06. JUMP POINT SEARCH / JPS (Minimalversion zum Präsentieren)
// ============================================================================
// Grundidee: Der "Sprint-Modus" für A* auf einem 2D-Kästchengitter!
// Normaler A* hält auf jedem einzelnen leeren Kästchen an.
// JPS sprintet in einer Richtung einfach durch, bis er auf einen wichtigen
// "Sprungpunkt" (Jump Point) trifft:
//   1. Das Ziel ist erreicht.
//   2. Neben uns endet eine Wand -> plötzlich entsteht eine neue Abzweigung
//      um die Ecke ("Forced Neighbor" / erzwungener Nachbar).
//   3. Bei einem Diagonal-Sprint findet ein Seitenblick einen Sprungpunkt.
//
// Nur diese wenigen Sprungpunkte werden geprüft – trotzdem bleibt der Weg
// GARANTIERT genauso kurz wie bei A*!
// ============================================================================

type Feld struct{ X, Y int }

// Ist das Kästchen innerhalb des Gitters und KEINE Wand ('#')?
func istFrei(gitter []string, x, y int) bool {
	return y >= 0 && y < len(gitter) && x >= 0 && x < len(gitter[0]) && gitter[y][x] != '#'
}

// Octile-Abstand: Perfekter Kompass für 8 Bewegungsrichtungen (gerade = 1, diagonal = √2).
func octile(a, b Feld) float64 {
	dx := math.Abs(float64(a.X - b.X))
	dy := math.Abs(float64(a.Y - b.Y))
	return math.Min(dx, dy)*math.Sqrt2 + math.Abs(dx-dy)
}

// jump ist das Herzstück von JPS: Sprintet von (x, y) in Richtung (dx, dy) vorwärts,
// bis entweder eine Wand kommt (false) oder ein wichtiger Sprungpunkt gefunden wird (true).
func jump(gitter []string, x, y, dx, dy int, ziel Feld) (Feld, bool) {
	nx, ny := x+dx, y+dy

	// Gegen eine Wand oder aus der Karte gelaufen -> Sackgasse!
	if !istFrei(gitter, nx, ny) {
		return Feld{}, false
	}
	// Kein Eckenschneiden: Diagonal darf man nur gehen, wenn beide Seitenfelder frei sind.
	if dx != 0 && dy != 0 && (!istFrei(gitter, x+dx, y) || !istFrei(gitter, x, y+dy)) {
		return Feld{}, false
	}
	// 1. Ziel erreicht -> sofort anhalten!
	if nx == ziel.X && ny == ziel.Y {
		return Feld{nx, ny}, true
	}

	// 2. Prüfen, ob hier eine interessante Abzweigung um eine Wand entsteht ("Forced Neighbor"):
	if dx != 0 && dy != 0 {
		// Bei Diagonal-Sprint kurz waagerecht und senkrecht zur Seite spähen:
		if _, ok := jump(gitter, nx, ny, dx, 0, ziel); ok {
			return Feld{nx, ny}, true
		}
		if _, ok := jump(gitter, nx, ny, 0, dy, ziel); ok {
			return Feld{nx, ny}, true
		}
	} else if dx != 0 {
		// Waagerechter Sprint: War hinter uns oben/unten eine Wand und jetzt ist es frei?
		if (!istFrei(gitter, nx-dx, ny+1) && istFrei(gitter, nx, ny+1)) ||
			(!istFrei(gitter, nx-dx, ny-1) && istFrei(gitter, nx, ny-1)) {
			return Feld{nx, ny}, true
		}
	} else {
		// Senkrechter Sprint: War hinter uns links/rechts eine Wand und jetzt ist es frei?
		if (!istFrei(gitter, nx+1, ny-dy) && istFrei(gitter, nx+1, ny)) ||
			(!istFrei(gitter, nx-1, ny-dy) && istFrei(gitter, nx-1, ny)) {
			return Feld{nx, ny}, true
		}
	}

	// Nichts Interessantes entdeckt -> einfach noch ein Kästchen weiter sprinten!
	return jump(gitter, nx, ny, dx, dy, ziel)
}

// JPS kombiniert A* mit der Sprint-Funktion jump().
func JPS(gitter []string, start, ziel Feld) ([]Feld, float64) {
	g := map[Feld]float64{start: 0}
	f := map[Feld]float64{start: octile(start, ziel)}
	vorgaenger := map[Feld]Feld{}
	besucht := map[Feld]bool{}

	alleRichtungen := [][2]int{
		{1, 0}, {-1, 0}, {0, 1}, {0, -1},
		{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
	}

	for {
		// Sprungpunkt mit kleinstem f-Wert auswählen.
		var aktuell Feld
		gefunden := false
		minF := math.Inf(1)
		for feld, wert := range f {
			if !besucht[feld] && wert < minF {
				minF = wert
				aktuell = feld
				gefunden = true
			}
		}
		if !gefunden || aktuell == ziel {
			break
		}
		besucht[aktuell] = true

		// Von diesem Sprungpunkt aus in alle Richtungen lossprinten!
		for _, r := range alleRichtungen {
			jp, ok := jump(gitter, aktuell.X, aktuell.Y, r[0], r[1], ziel)
			if !ok || besucht[jp] {
				continue
			}
			neuesG := g[aktuell] + octile(aktuell, jp)
			if alt, existiert := g[jp]; !existiert || neuesG < alt {
				g[jp] = neuesG
				f[jp] = neuesG + octile(jp, ziel)
				vorgaenger[jp] = aktuell
			}
		}
	}

	// Liste der gefundenen Sprungpunkte rückwärts zusammensetzen.
	if _, ok := g[ziel]; !ok {
		return nil, math.Inf(1)
	}
	sprungpunkte := []Feld{}
	for fCurr := ziel; ; fCurr = vorgaenger[fCurr] {
		sprungpunkte = append([]Feld{fCurr}, sprungpunkte...)
		if fCurr == start {
			break
		}
	}
	return sprungpunkte, g[ziel]
}

func main() {
	// Kleines 2D-Gitter: '.' = frei, '#' = Wand
	gitter := []string{
		"............",
		"....#.......",
		"....#.......",
		"....#.......",
		"............",
	}
	start := Feld{X: 1, Y: 2}
	ziel := Feld{X: 10, Y: 2}

	sprungpunkte, dist := JPS(gitter, start, ziel)
	fmt.Printf("JPS: Nur %d Sprungpunkte statt aller Zwischenfelder!\n", len(sprungpunkte))
	fmt.Printf("Sprungpunkte = %v, Länge = %.2f Zellen\n", sprungpunkte, dist)
}
