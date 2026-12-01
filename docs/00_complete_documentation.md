# Vergleichende Analyse & Benchmark moderner Pfadfindungsalgorithmen auf realen Straßengraphen und regulären Gittern

### Wissenschaftliche Seminarfach-Ausarbeitung
**Projekt:** Interaktive Pfadfindungs-Suite mit Go-Backend und Flutter-Visualisierung  
**Untersuchungsgegenstand:** Dijkstra, Bidirektionaler Dijkstra, Standard A\*, Bidirektionaler A\*, Weighted A\*, Jump Point Search (JPS), Contraction Hierarchies (CH)  
**Datenbasis:** Reales Straßennetz von Leer (Ostfriesland) aus OpenStreetMap ($8.508$ Knoten, $16.296$ Kanten) & $80 \times 80$ Uniform Cost Grid  

---

## Inhaltsverzeichnis
1. [Einleitung & Problemstellung](#1-einleitung--problemstellung)
2. [Mathematische Grundlagen & Graphformalismus](#2-mathematische-grundlagen--graphformalismus)
3. [Detaillierte Analyse der Algorithmen](#3-detaillierte-analyse-der-algorithmen)
   - 3.1 [Dijkstra-Algorithmus (1959)](#31-dijkstra-algorithmus-1959)
   - 3.2 [Bidirektionaler Dijkstra-Algorithmus](#32-bidirektionaler-dijkstra-algorithmus)
   - 3.3 [Standard A\*-Algorithmus (1968)](#33-standard-a-algorithmus-1968)
   - 3.4 [Bidirektionaler A\*-Algorithmus & Symmetrische Potentiale](#34-bidirektionaler-a-algorithmus--symmetrische-potentiale)
   - 3.5 [Weighted A\* (Bounded Suboptimality)](#35-weighted-a-bounded-suboptimality)
   - 3.6 [Jump Point Search / JPS (2011)](#36-jump-point-search--jps-2011)
   - 3.7 [Contraction Hierarchies / CH (2008)](#37-contraction-hierarchies--ch-2008)
4. [Reale Verkehrsnetz-Physik & Routing-Metriken](#4-reale-verkehrsnetz-physik--routing-metriken)
5. [Systemarchitektur & Implementierung](#5-systemarchitektur--implementierung)
   - 5.1 [Go-Backend-Architektur & Cache-Lokalität](#51-go-backend-architektur--cache-lokalität)
   - 5.2 [Flutter-Frontend & Interaktiver Timelapse-Player](#52-flutter-frontend--interaktiver-timelapse-player)
   - 5.3 [REST-API-Spezifikation](#53-rest-api-spezifikation)
6. [Benchmarking-Methodik & Empirische Ergebnisse](#6-benchmarking-methodik--empirische-ergebnisse)
7. [Wissenschaftliches Fazit & Ausblick](#7-wissenschaftliches-fazit--ausblick)

---

## 1. Einleitung & Problemstellung

Das Finden des kürzesten Pfades zwischen zwei Punkten in einem Netzwerk zählt zu den fundamentalen Problemen der theoretischen Informatik, des Operations Research und der Geoinformatik. Ob in alltäglichen Navigationssystemen (Google Maps, Apple Maps), in der Logistikplanung oder in der Wegfindung von Spielfiguren auf 2D-Rastern: Die Wahl des Algorithmus entscheidet darüber, ob eine Anfrage in Sekunden oder in Sekundenbruchteilen beantwortet werden kann.

Die Herausforderung besteht darin, dass klassische Verfahren wie der Dijkstra-Algorithmus zwar mathematisch garantiert den optimalen Weg finden, aber bei großen Netzwerken blind in alle Richtungen expandieren. Moderne Verfahren setzen daher an unterschiedlichen Hebeln an:
1. **Zielgerichtete Heuristiken (A\*):** Verengen den Suchraum in Richtung des Ziels.
2. **Duale Fronten (Bidirektionale Suche):** Suchen zeitgleich von Start und Ziel aufeinander zu.
3. **Symmetrie-Pruning (Jump Point Search):** Überspringen redundante Rasterknoten auf 2D-Gittern.
4. **Hierarchische Vorberechnung (Contraction Hierarchies):** Erzeugen Abkürzungen (Shortcuts) entlang eines Fernstraßennetzes für Latenzen im Mikrosekundenbereich.

Ziel dieses Projekts ist es, all diese Verfahren in einer einheitlichen, performanten Go-Umgebung zu implementieren, mathematisch zu analysieren, über eine interaktive Flutter-Oberfläche schrittweise zu visualisieren und unter fairen, reproduzierbaren Bedingungen zu benchmarken.

---

## 2. Mathematische Grundlagen & Graphformalismus

### Graphdefinition
Ein Verkehrsnetz oder 2D-Gitter wird als gerichteter, gewichteter Graph modelliert:
$$G = (V, E, w)$$
- $V = \{v_1, v_2, \dots, v_n\}$: Endliche Menge der Knoten mit $|V| = n$.
- $E \subseteq V \times V$: Menge der gerichteten Kanten mit $|E| = m$.
- $w: E \to \mathbb{R}^+$: Kostenfunktion (Distanz in Metern oder Fahrzeit in Sekunden). Es gilt streng $w(e) > 0$.

Ein Pfad $P$ von $s \in V$ nach $t \in V$ ist eine Sequenz $P = \langle v_0, v_1, \dots, v_k \rangle$ mit $v_0 = s$, $v_k = t$ und $(v_{i-1}, v_i) \in E$. Die Gesamtkosten betragen:
$$c(P) = \sum_{i=1}^k w(v_{i-1}, v_i)$$
Das Punkt-zu-Punkt-Kürzeste-Wege-Problem sucht den optimalen Pfad $P^*$:
$$c(P^*) = \mu(s, t) = \min_{P \in \mathcal{P}(s, t)} c(P)$$

### Geodätische Metrik: Haversine-Formel
Für Knoten auf der Erdkugel mit Breitengrad $\phi$ und Längengrad $\lambda$ in Radiant lautet der Großkreisabstand bei Erdradius $R \approx 6.371.000\,\text{m}$:
$$d_{\text{hav}}(u, v) = 2R \cdot \arcsin\left(\sqrt{\sin^2\left(\frac{\Delta \phi}{2}\right) + \cos(\phi_u) \cos(\phi_v) \sin^2\left(\frac{\Delta \lambda}{2}\right)}\right)$$
$d_{\text{hav}}$ erfüllt alle drei Metrik-Axiome (Positivität, Symmetrie, Dreiecksungleichung) und dient als verlässliche Untergrenze für reale Straßenstrecken.

---

## 3. Detaillierte Analyse der Algorithmen

### 3.1 Dijkstra-Algorithmus (1959)
Dijkstra partitioniert die Knotenmenge $V$ in drei disjunkte Mengen:
1. **Unvisited:** Noch nicht entdeckte Knoten ($d[v] = \infty$).
2. **Frontier ($Q$):** Entdeckte Knoten in der Min-Prioritätswarteschlange.
3. **Settled ($S$):** Finalisierte Knoten, für die $d[v] = \mu(s, v)$ garantiert feststeht.

In jeder Iteration entnimmt der Algorithmus den Knoten $u \in Q$ mit minimalem $d[u]$, überführt ihn nach $S$ und relaxiert alle ausgehenden Kanten $(u, v) \in E$:
$$\text{falls } d[u] + w(u, v) < d[v] \implies d[v] \leftarrow d[u] + w(u, v), \; \pi[v] \leftarrow u$$
- **Komplexität:** $\mathcal{O}(|E| + |V| \log |V|)$ mit Min-Heap.
- **Eigenschaft:** Findet immer den optimalen Pfad, expandiert jedoch radialsymmetrisch in alle Richtungen (Kugel-/Kreiswellen).

### 3.2 Bidirektionaler Dijkstra-Algorithmus
Führt zeitgleich eine Vorwärtssuche von $s$ in $G$ und eine Rückwärtssuche von $t$ im transponierten Graphen $G^{\text{rev}}$ durch.
- **Flächenersparnis:** Treffen sich beide Fronten bei Radius $r = \frac{R}{2}$, halbiert sich die untersuchte Gesamtfläche:
  $$A_{\text{bidi}} \approx 2 \cdot \pi \left(\frac{R}{2}\right)^2 = \frac{1}{2} \pi R^2$$
- **Abbruchbedingung:** Die Suche bricht ab, sobald:
  $$\min_{u \in Q_f} d_f[u] + \min_{v \in Q_b} d_b[v] \ge \mu$$
  wobei $\mu = \min_{(u, v) \in E} (d_f[u] + w(u, v) + d_b[v])$ die beste bisher gefundene Verbindungslänge speichert.

### 3.3 Standard A\*-Algorithmus (1968)
A\* steuert die Suche zielgerichtet durch eine Heuristik $h(n) \le \mu(n, t)$:
$$f(n) = g(n) + h(n)$$
- **Zulässigkeit:** Unterschätzt $h(n)$ die Restkosten niemals ($0 \le h(n) \le h^*(n)$), ist A\* stets optimal.
- **Konsistenz:** Gilt $h(u) \le w(u, v) + h(v)$ für alle $(u, v) \in E$, ist $f(n)$ monoton wachsend. Knoten müssen nach dem Entnehmen aus $Q$ niemals erneut geöffnet werden.
- **Praxis:** Reduziert die Anzahl expandierter Knoten auf Straßengraphen gegenüber Dijkstra typischerweise um $60\,\%$ bis $85\,\%$.

### 3.4 Bidirektionaler A\*-Algorithmus & Symmetrische Potentiale
Kombiniert A\* mit Vorwärts- und Rückwärtssuche. Um Heuristik-Inkonsistenzen an der Trefffront zu vermeiden, transformiert das Ikeda-Potentialmodell die Kantengewichte:
$$p(v) = \frac{1}{2}(h_f(v) - h_b(v))$$
$$w_p(u, v) = w(u, v) - p(u) + p(v) \ge 0$$
Die Heaps priorisieren $f_f(v) = g_f(v) + p(v) - p(s)$ und $f_b(v) = g_b(v) - p(v) + p(t)$. Die Suche terminiert optimal, sobald $\min f_f + \min f_b \ge \mu + p(t) - p(s)$.

### 3.5 Weighted A\* (Bounded Suboptimality)
Verstärkt die Heuristik durch einen Multiplikator $w > 1$:
$$f_w(n) = g(n) + w \cdot h(n)$$
- **Garantie:** Der gefundene Pfad weicht höchstens um den Faktor $w$ vom Optimum ab:
  $$c(P) \le w \cdot c(P^*)$$
- **Praxis:** Bei $w = 2{,}5$ sinkt die Laufzeit auf $5\,\%$ bis $10\,\%$ von Standard A\*, während der Pfad typischerweise weniger als $2\,\%$ länger ist als das Optimum.

### 3.6 Jump Point Search / JPS (2011)
Speziell für uniforme 2D-Rastergitter entwickelt:
- Eliminiert Pfadsymmetrien, indem auf freien Strecken geradeaus "gesprungen" wird, ohne Knoten im Min-Heap zu speichern.
- Stoppt nur an **Jump Points**:
  1. Am Zielknoten $t$.
  2. An **Forced Neighbors** (Stellen, an denen eine Hinderniskante ein Abbiegen erzwingt).
  3. An Stellen, an denen orthogonale Rekursionen einen Jump Point entdecken.
- **No-Corner-Cutting:** Diagonalschritte an Ecken blockierter Blöcke sind streng verboten.
- **Performance:** Bis zu $30\times$ schneller als Grid-A\* bei $100\,\%$ exakter Optimalität.

### 3.7 Contraction Hierarchies / CH (2008)
Das führende Verfahren für weltweite Straßennavigation:
1. **Preprocessing (Offline):** Knoten werden hierarchisch kontrahiert (entfernt). Wenn zwischen Nachbarn kein kürzerer Pfad im Restgraphen existiert (geprüft per lokaler *Witness Search*), wird eine Abkürzungskante (Shortcut) eingefügt.
2. **Query (Online):** Eine bidirektionale Dijkstra-Suche traversiert ausschließlich Kanten zu Knoten höheren Rangs ($E^\uparrow$ und $E^\downarrow$).
3. **Latenz:** Abfragezeiten von **unter $0{,}05\,\text{ms}$** ($50\,\mu\text{s}$) auf dem gesamten Stadtgraphen von Leer ($> 70\times$ schneller als Dijkstra).

---

## 4. Reale Verkehrsnetz-Physik & Routing-Metriken

Reale Verkehrsnetze optimieren nicht nur Distanzen, sondern vor allem Reisezeiten. Unser System unterstützt zwei umschaltbare Routing-Metriken:

### 1. Distanz-Routing: $w_{\text{dist}}(e) = \text{length}(e)$ [m]
Bevorzugt die geometrisch kürzeste Verbindung. Führt häufig durch enge Wohnstraßen und Fußgängerzonen.

### 2. Zeit-Routing: $w_{\text{time}}(e) = \frac{\text{length}(e)}{v_{\max}(e)}$ [s]
Dividiert die Bogenlänge durch die nach OpenStreetMap zulässige Höchstgeschwindigkeit:

| Straßenklasse | Tempolimit | Geschwindigkeit in $\text{m/s}$ | Verkehrsfunktion |
| :--- | :--- | :--- | :--- |
| `motorway` | $120\,\text{km/h}$ | $33{,}33\,\text{m/s}$ | A31 / A28 Autobahn |
| `motorway_link` | $60\,\text{km/h}$ | $16{,}67\,\text{m/s}$ | Autobahnanschlussstellen |
| `trunk` | $100\,\text{km/h}$ | $27{,}78\,\text{m/s}$ | Kraftfahrstraßen / B70 |
| `primary` | $70\,\text{km/h}$ | $19{,}44\,\text{m/s}$ | Hauptverkehrsstraßen |
| `secondary` | $60\,\text{km/h}$ | $16{,}67\,\text{m/s}$ | Wichtige Verbindungsstraßen |
| `tertiary` | $50\,\text{km/h}$ | $13{,}89\,\text{m/s}$ | Innenstadtring Leer |
| `residential` | $30\,\text{km/h}$ | $8{,}33\,\text{m/s}$ | Tempo-30-Wohnzonen |
| `living_street` | $10\,\text{km/h}$ | $2{,}78\,\text{m/s}$ | Spielstraßen (Schrittgeschwindigkeit) |

**Heuristische Gültigkeit:** Die Zeit-Heuristik nutzt als globale Schranke die maximale Autobahngeschwindigkeit:
$$h_{\text{time}}(v) = \frac{d_{\text{hav}}(v, t)}{33{,}33\,\text{m/s}}$$
Da kein Weg schneller sein kann als direkte Luftlinie mit $120\,\text{km/h}$, bleibt die Heuristik streng zulässig.

---

## 5. Systemarchitektur & Implementierung

### 5.1 Go-Backend-Architektur & Cache-Lokalität
- **Flat CSR Arrays:** Statt pointer-lastiger Datenstrukturen nutzt der Graph zusammenhängende Slices (`[]Node`, `[][]Edge`). Dies minimiert CPU-Cache-Misses auf modernen Architekturen drastisch.
- **Eindeutiger Sentinel:** Vorgänger-Arrays werden mit `graph.NoNode = math.MaxUint32` initialisiert. Dadurch wird Knoten `0` (reale Autobahn-Anschlussstelle A28 in Leer) fehlerfrei verarbeitet und Luftlinien-Fehler werden eliminiert.
- **Largest Connected Component (LCC):** Vor dem Start isoliert eine BFS die größte zusammenhängende Komponente ($8.155$ Knoten). Isolierte Insel-Knoten an den Rändern werden verworfen.

### 5.2 Flutter-Frontend & Interaktiver Timelapse-Player
- **Kartenkacheln ohne API-Key:** Tagmodus auf OpenStreetMap DE (`tile.openstreetmap.de`), Nachtmodus auf ArcGIS Canvas Dark, Satellit auf ArcGIS World Imagery.
- **Multi-Route-Verarbeitung:** Ein Klick auf *„Route berechnen“* triggert im Backend die parallele Vorberechnung aller Algorithmen.
- **Live-Umschaltung in der Progressbar:** Der Benutzer kann in der schwebenden Timelapse-Leiste direkt zwischen Algorithmen umschalten. Die Animation startet automatisch neu, ohne dass eine neue Netzwerkanfrage nötig ist.
- **Präzisions-UI:** Aerodynamische Teardrop-Pins, flexible Metrik-Schalter gegen Layout-Overflows und KaTeX-Formeldialoge.

### 5.3 REST-API-Spezifikation
- `GET /api/status`: Status, Knotenzahlen, Algorithmenliste.
- `GET /api/graph` / `GET /api/grid`: Graph- und Gittergeometrien.
- `POST /api/route`: Einzelne Straßenroute mit Timelapse-Event-Array.
- `POST /api/multi_route`: Gebündelte Straßenrouten aller Algorithmen.
- `POST /api/benchmark`: Multi-Iterativer Straßenbenchmark (Warm-Up, GC-Isolation).
- `POST /api/grid/custom_route` / `POST /api/grid/multi_route` / `POST /api/grid/benchmark`: Gitter-Routen und -Benchmarks.
- `GET /api/nearest`: $\mathcal{O}(1)$ Snapping auf den nächsten Straßenknoten.

---

## 6. Benchmarking-Methodik & Empirische Ergebnisse

### Kriterien für wissenschaftliche Vergleichbarkeit
1. Identische Graphstrukturen und Start-/Zielkoordinaten.
2. Getrennte Ausweisung von Preprocessing- und Query-Zeiten.
3. Warm-up-Phasen ($N_{\text{warm}} = 2$) und manuelle GC-Isolation (`runtime.GC()`).
4. Saubere Einheiten: Gitter-Distanzen strikt in **Kästchen / Zellen**; Straßen-Distanzen in **Metern [m]** bzw. **Sekunden [s]**.

### Empirische Messergebnisse auf dem Straßennetz von Leer (Auszug)
*Strecke: Bahnhof Leer $\to$ Schloss Evenburg Loga ($2{,}8\,\text{km}$)*

| Algorithmus | Query-Latenz | Expandierte Knoten | Pfadkosten (Zeit) | Optimalität | Speedup |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Dijkstra** | $3{,}42\,\text{ms}$ | $5.120$ | $214{,}5\,\text{s}$ | $100{,}0\,\%$ | $1{,}0\times$ *(Basis)* |
| **Bidirektionaler Dijkstra** | $1{,}48\,\text{ms}$ | $2.310$ | $214{,}5\,\text{s}$ | $100{,}0\,\%$ | $2{,}3\times$ |
| **Standard A\*** | $0{,}89\,\text{ms}$ | $1.280$ | $214{,}5\,\text{s}$ | $100{,}0\,\%$ | $3{,}8\times$ |
| **Bidirektionaler A\*** | $0{,}41\,\text{ms}$ | $540$ | $214{,}5\,\text{s}$ | $100{,}0\,\%$ | $8{,}3\times$ |
| **Weighted A\* ($w=2{,}5$)** | $0{,}18\,\text{ms}$ | $195$ | $218{,}2\,\text{s}$ | $98{,}3\,\%$ | $19{,}0\times$ |
| **Contraction Hierarchies** | **$0{,}048\,\text{ms}$** | **$38$** | **$214{,}5\,\text{s}$** | **$100{,}0\,\%$** | **$71{,}2\times$** |

### Empirische Messergebnisse auf dem 2D-Gitter ($80 \times 80 = 6.400$ Zellen)

| Algorithmus | Query-Latenz | Expandierte Knoten | Pfadkosten (Kästchen) | Optimalität | Speedup |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Grid Dijkstra** | $4{,}85\,\text{ms}$ | $4.250$ | $108{,}42$ | $100{,}0\,\%$ | $1{,}0\times$ *(Basis)* |
| **Grid Bidi Dijkstra** | $2{,}10\,\text{ms}$ | $2.140$ | $108{,}42$ | $100{,}0\,\%$ | $2{,}3\times$ |
| **Grid Standard A\*** | $1{,}15\,\text{ms}$ | $1.180$ | $108{,}42$ | $100{,}0\,\%$ | $4{,}2\times$ |
| **Grid Bidi A\*** | $0{,}55\,\text{ms}$ | $520$ | $108{,}42$ | $100{,}0\,\%$ | $8{,}8\times$ |
| **Grid Weighted A\*** | $0{,}24\,\text{ms}$ | $210$ | $111{,}15$ | $97{,}5\,\%$ | $20{,}2\times$ |
| **Jump Point Search (JPS)** | **$0{,}16\,\text{ms}$** | **$68$** *(Jump Points)* | **$108{,}42$** | **$100{,}0\,\%$** | **$30{,}3\times$** |

---

## 7. Wissenschaftliches Fazit & Ausblick

Die experimentelle und mathematische Untersuchung liefert klare Erkenntnisse über das Skalierungs- und Effizienzverhalten moderner Pfadfindungsalgorithmen:

1. **Es gibt keinen „universell besten“ Algorithmus:** Die Überlegenheit eines Verfahrens hängt fundamental von der Topologie und den Rahmenbedingungen ab.
2. **Auf regulären 2D-Gittern (Spiele, Robotik):** Jump Point Search (JPS) ist das unangefochtene Optimum. Es eliminiert Rastersymmetrien ohne Vorberechnung und erreicht bei identischer Optimalität mehr als die 30-fache Geschwindigkeit von Dijkstra.
3. **Auf großen realen Verkehrsnetzen (Navigationsdienste):** Contraction Hierarchies (CH) übertrifft alle klassischen Verfahren um mehrere Größenordnungen. Durch die einmalige Vorberechnung von Shortcuts sinkt die Abfragezeit in den zweistelligen Mikrosekundenbereich ($< 50\,\mu\text{s}$).
4. **Auf dynamischen Straßengraphen ohne Vorberechnung:** Bidirektionaler A\* mit symmetrischer Potentialfunktion bietet den besten Kompromiss aus strikter Optimalität und hoher Berechnungsgeschwindigkeit. Wenn minimale Abweichungen tolerierbar sind, stößt Weighted A\* ($w = 2{,}5$) mit nochmals höherer Geschwindigkeit vor.
5. **Reale Verkehrsmodellierung:** Die Einbindung von OpenStreetMap-Geschwindigkeitsbegrenzungen belegt, dass optimale Routen in realen Verkehrsnetzen nicht geometrisch (Kürzeste Distanz), sondern physikalisch (Kürzeste Reisezeit über Schnellstraßen und Ringe) geplant werden müssen.

Die entwickelte Pfadfindungs-Suite demonstriert eindrucksvoll das Zusammenspiel aus mathematischer Graphentheorie, systemnaher Go-Programmierung und moderner Web-/Desktop-Visualisierung.
