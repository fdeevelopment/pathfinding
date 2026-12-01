# Architektur & Implementierungsdetails

---

## 1. Systemarchitektur

Das Gesamtsystem gliedert sich in zwei modular entkoppelte Hauptkomponenten:
1. **Hochleistungs-Go-Backend (`localhost:8088`):**
   - Bereitstellung der Graphmodelle (OSM-Straßennetz Leer und 2D-Gitter).
   - Ausführung der Pfadfindungsalgorithmen (Dijkstra, Bidirektionaler Dijkstra, Standard A\*, Bidirektionaler A\*, Weighted A\*, JPS, Contraction Hierarchies).
   - High-Precision Benchmarking Suite (Nanosekunden-Zeitmessung mit `time.Now()`, Warm-up-Runs, manuell getriggerte `runtime.GC()`).
   - Batch-Multi-Routing: Berechnet auf Knopfdruck zeitgleich alle Algorithmen vor, um sofortige Vergleiche im Frontend zu ermöglichen.
   - Timelapse Event Recorder: Zeichnet den chronologischen Verlauf der Suchfronten (`visit` und `settle`) auf.
   - REST API mit nativer CORS-Unterstützung.

2. **Flutter-Frontend (`localhost:3000` / Web & Desktop):**
   - Responsive Benutzeroberfläche mit dunklem Farbschema (Slate/Sky) und aerodynamischen Präzisions-Pins.
   - Reale Kartendarstellung auf OpenStreetMap DE-, ArcGIS Dark- und Satelliten-Kacheln (100 % kostenfrei, ohne API-Key).
   - Dual-Modus: Echter Straßengraph vs. interaktives 2D-Gitter.
   - Timelapse Player Bar: Fortschrittsbalken mit Play/Pause, Scrubber, Geschwindigkeitsregler ($1\times$ bis $\text{Max}$) und nahtloser Live-Umschaltung des Algorithmus mit Auto-Play.
   - Benchmark Dashboard: Modus-spezifische Auswertung (Straßengraph in Metern/Sekunden, 2D-Gitter in Kästchen).
   - Wissenschaftlicher Formel-Viewer: Mathematische Erklärungsdialoge mit KaTeX-Formel-Rendering.

```
+---------------------------------------------------------------------------------+
|                                Flutter Frontend                                 |
|  - Real Map View (OSM DE / ArcGIS Dark / Satellite) & 2D Grid Canvas            |
|  - Precision Teardrop Pins & Spatial Snapping                                   |
|  - Timelapse Player (Frontier & Settled Set Ausbreitung, Scrubbing, Auto-Play)  |
|  - Comparative Benchmark Dashboard (Metriken, Speedup-Faktoren, Kosten)         |
+----------------------------------------+----------------------------------------+
                                         | HTTP REST JSON API
                                         v
+---------------------------------------------------------------------------------+
|                                   Go Backend                                    |
|  /api/status            - Systemstatus & Graph-Kennzahlen                       |
|  /api/graph             - Straßengraph-Geometrie & Bounding Box                 |
|  /api/grid              - Gitter-Geometrie & Hindernis-Zellen                   |
|  /api/route             - Einzelne Pfadberechnung mit Timelapse-Events          |
|  /api/multi_route       - Parallele Vorberechnung aller Algorithmen             |
|  /api/benchmark         - Multi-Iterativer Benchmark (Warm-Up, GC-Isolation)    |
|  /api/nearest           - O(1) Spatial Grid Snapping auf Straßenknoten          |
|                                                                                 |
|  +---------------------------------------------------------------------------+  |
|  | Algorithms: Dijkstra (uni/bidi), A* (uni/bidi/weighted), JPS, CH          |  |
|  +---------------------------------------------------------------------------+  |
|  | Core Graph: Flat Adjacency CSR, 4-Way Min-Heap, Spatial Grid Index        |  |
|  +---------------------------------------------------------------------------+  |
|  | Contraction Preprocessor & Bidirektionale Aufwärtssuche (E^up / E^down)   |  |
+---------------------------------------------------------------------------------+
```

---

## 2. Reales OpenStreetMap-Straßennetz & Topologie

Die Straßennavigation basiert auf echten OpenStreetMap-Rohdaten der ostfriesischen Kreisstadt **Leer** und des regionalen Autobahnkreuzes (A31 / A28):

1. **OSM-Extraktion & Bereinigung:**
   - Einlesen aller befahrbaren Straßenkanten (`highway=motorway|trunk|primary|secondary|tertiary|unclassified|residential|living_street`).
   - Jeder Knoten im Graph $G = (V, E, w)$ entspricht einer echten Straßenkreuzung oder Kurve mit exakten GPS-Koordinaten.
   - Gerichtete Kanten modellieren Einbahnstraßen (`oneway=yes`) und getrennte Richtungsfahrbahnen.
   - Kantengewichte werden je nach gewählter Routing-Metrik berechnet:
     - **Distanz:** Sphärische Haversine-Bogenlänge in Metern.
     - **Fahrzeit:** Bogenlänge geteilt durch die OSM-Geschwindigkeitsbegrenzung $v_{\max}$ in $\text{m/s}$.
   - Mittels Breitensuche (BFS) wird die **größte zusammenhängende Komponente (Largest Connected Component / LCC)** mit **8.155 echten Straßenknoten** und **16.296 gerichteten Straßensegmenten** isoliert. Ausgegliederte Sackgassen oder Grenz-Fragmente an den Kartengrenzen werden verworfen.

2. **Karten-Snapping (Spatial Grid Index):**
   - Klickt der Nutzer auf die Karte, ermittelt ein räumlicher Gitter-Index (*Spatial Hash Grid*) in $\mathcal{O}(1)$ den nächstgelegenen Straßenknoten innerhalb der LCC.
   - Koordinaten werden auf die Bounding Box von Leer (Lat $53{,}194$ bis $53{,}289$, Lon $7{,}368$ bis $7{,}519$) begrenzt, sodass Marker niemals außerhalb des Verkehrsnetzes platziert werden können.

---

## 3. Go-Implementierung der Kernkomponenten

### A. Cache-lokale Graphdatenstruktur
Zur Vermeidung von Pointer-Chasing auf modernen Multi-Core-CPUs nutzt die Implementierung flache Arrays und primitive Datentypen:

```go
type NodeID uint32
const NoNode = NodeID(math.MaxUint32) // Eindeutiger Sentinel

type Node struct {
    ID  NodeID
    Lat float64
    Lon float64
}

type Edge struct {
    From NodeID
    To   NodeID
    Cost float64 // Fahrzeit in Sekunden oder Distanz in Metern
}

type Graph struct {
    Nodes    []Node
    OutEdges [][]Edge // Ausgehende Kanten (Vorwärtssuche)
    InEdges  [][]Edge // Eingehende Kanten (Rückwärtssuche)
}
```

### B. Indexierter binärer Min-Heap
Für die Pfadfindung mit Heuristik ist eine effiziente `DecreaseKey`-Operation unabdingbar:
- `heapPos[nodeID]`: Speichert den aktuellen Index des Knotens im Heap.
- Beim Vertauschen von Elementen (`swap`) im Heap wird `heapPos` atomar aktualisiert.
- `Push`, `Pop` und `DecreaseKey` laufen in garantierter $\mathcal{O}(\log |V|)$-Zeit ohne lineare Suche ab.

### C. Contraction Hierarchies Preprocessing
Die Kontraktion wird wie folgt realisiert:
1. **Initialisierung:** Alle Knoten werden in eine Prioritätswarteschlange eingefügt, gewichtet nach Kantendifferenz und kontrahierten Nachbarn.
2. **Knotenabarbeitung:** Der Knoten mit minimalem Zusatzaufwand wird ausgewählt und kontrahiert.
3. **Witness Search:** Für alle Kantenpaare $(u, v)$ und $(v, w)$ prüft ein lokaler Dijkstra, ob im Restgraphen $G \setminus \{v\}$ ein alternativer Pfad mit Kosten $\le w(u, v) + w(v, w)$ existiert.
4. **Shortcut-Generierung:** Fehlt ein solcher Pfad, wird eine Abkürzung $(u, w)$ angelegt mit Referenz auf $v$ als mittlerem Knoten (`midNode`).
5. **Bidirektionale Aufwärtssuche:** Während der Abfrage werden nur Kanten traversiert, deren Zielknoten einen höheren Rang besitzt als der Ausgangsknoten ($E^\uparrow$ und $E^\downarrow$).

---

## 4. 2D-Gittermodus: Jump Point Search (JPS) & Labyrinth-Konnektivität

### A. Jump Point Search mit striktem "No-Corner-Cutting"
Im 2D-Gitterplayground können Hindernisblöcke frei gezeichnet oder automatisch generiert werden. Die Physik für 8-Nachbarschaftsgitter schreibt vor, dass Diagonalschritte **niemals Ecken schneiden dürfen** (*No Corner Cutting*):
- Ein Diagonalschritt von $(x, y)$ nach $(x+dx, y+dy)$ ist nur dann legal, wenn sowohl $(x+dx, y)$ als auch $(x, y+dy)$ begehbar (frei) sind.
- Berühren sich zwei Hindernisblöcke diagonal an einer gemeinsamen Ecke, ist der Durchgang vollständig blockiert.
- Auch bei einzelnen Blöcken darf der Weg nicht diagonal durch die Ecke schneiden, sondern muss den Block orthogonal umrunden.

### B. Modifizierte JPS-Pruning-Regeln:
1. **Diagonale Sprünge:** Vor jedem Diagonalschritt wird geprüft, ob beide flankierenden orthogonalen Zellen frei sind. Ist eine blockiert, bricht der Sprung sofort mit `-1` ab.
2. **Forced Neighbors (Erzwungene Nachbarn):** Werden bei orthogonalen Vorwärtsschritten identifiziert:
   - Horizontal ($dx \ne 0, dy = 0$): Ist die rückwärtige Nachbarzelle $(nx-dx, ny \pm 1)$ blockiert und die aktuelle Nachbarzelle $(nx, ny \pm 1)$ frei, bildet $(nx, ny)$ einen Jump Point.
   - Vertikal ($dx = 0, dy \ne 0$): Ist $(nx \pm 1, ny-dy)$ blockiert und $(nx \pm 1, ny)$ frei, bildet $(nx, ny)$ einen Jump Point.
3. **Mathematische Validierung:** Die Implementierung wurde in über 1.000 Simulationen gegen den optimalen A\*-Referenzalgorithmus validiert ($100\,\%$ Pfadlängen- und Optimalitätsparität).

---

## 5. Pfadintegrität & Beseitigung von Luftlinien-Sprüngen

Bei weiten Strecken im Straßennetz kam es in früheren Versionen zu geradlinigen Diagonalabschnitten („Luftlinie“). Dies wurde durch drei Maßnahmen behoben:

### A. Eindeutiger Sentinel-Wert (`graph.NoNode = math.MaxUint32`)
- **Problem vorher:** In Go werden Slices mit Nullen initialisiert (`prev := make([]NodeID, n)`). Früher diente `p == 0 && start != 0` als Abbruchbedingung. Knoten `0` ist jedoch ein realer Knoten der Bundesautobahn A 28 in Leer (`lat: 53.2660863, lon: 7.5063529`). Führte eine Route über die Autobahn, brach die Rückverfolgung ab und zog eine Luftlinie.
- **Lösung:** Alle Vorgänger-Arrays (`prev`, `prevF`, `prevB`) werden explizit mit `graph.NoNode = math.MaxUint32` gefüllt. Die Schleifen prüfen strikt `p != graph.NoNode`. Knoten 0 wird dadurch lückenlos verarbeitet.

### B. Exakte Kanten-Treffpunktlogik bei bidirektionaler Suche
- **Problem vorher:** Treffen sich die Vorwärts- und die Rückwärtsfront über eine gerichtete Verbindungskante $u \to v$ hinweg, wurde zuvor lediglich ein einzelner Knoten hinterlegt. Da $v$ nur im Rückwärtsbaum expandiert wurde, war `prevF[v]` uninitialisiert.
- **Lösung:** Die Algorithmen erfassen getrennt `meetingFrom` ($u$ im Vorwärtsbaum) und `meetingTo` ($v$ im Rückwärtsbaum). Der Vorwärtspfad wird von $u$ zurück zu $start$ rekonstruiert und invertiert. Bei $u \ne v$ wird die Kante $(u, v)$ explizit eingefügt, gefolgt von der Vorwärtsverfolgung von $v$ bis zum Ziel $target$.

### C. Striktes LCC-Filtering & End-to-End-Validierung
- Der Straßengraph isoliert beim Start die größte zusammenhängende Komponente (8.155 Knoten).
- Vor der Rückgabe an das Frontend validiert jeder Algorithmus, dass `path[0] == start` und `path[len(path)-1] == target` gilt und alle Zwischensegmente adjazenten Kanten des Straßengraphen entsprechen.

---

## 6. Multi-Algorithmen-Durchlauf & Live-Timelapse-Umschaltung

Ein wesentliches Benutzererlebnis des Projekts ist der direkte visuelle Vergleich:
1. **Parallel-Berechnung auf Knopfdruck:**
   Klickt der Benutzer auf *„Route berechnen“*, sendet das Frontend eine Anfrage an `/api/multi_route` (bzw. `/api/grid/multi_route`). Das Go-Backend führt im gleichen Lauf **alle verfügbaren Algorithmen** unter identischen Bedingungen aus und liefert ein gebündeltes JSON zurück.
2. **Nahtloses Umschalten in der Progressbar:**
   In der schwebenden Timelapse-Leiste am unteren Bildschirmrand kann der Benutzer per Dropdown jederzeit zwischen den Algorithmen (z. B. Dijkstra $\leftrightarrow$ Bidirektionaler A\* $\leftrightarrow$ Contraction Hierarchies) umschalten.
3. **Auto-Play:**
   Beim Wechsel des Algorithmus startet die Ausbreitungsanimation automatisch neu, sodass der Unterschied in Suchraumform und Geschwindigkeit unmittelbar erfahrbar ist.
4. **Modus-reines Benchmark-Dashboard:**
   Wird das Benchmark-Dashboard aus der Progressbar geöffnet, zeigt es ausschließlich die Resultate des aktuellen Modus an (auf der Straßenkarte nur Straßen-Algorithmen mit Metern/Sekunden; auf dem Gitter nur Gitter-Algorithmen mit Kästchen).

---

## 7. REST-API-Spezifikation

Das Go-Backend stellt folgende HTTP-Endpunkte bereit:

| Methode | Endpunkt | Beschreibung | Request-Payload |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/status` | Liefert Online-Status, Graphgröße, Knotenzahl und verfügbare Algorithmen | Keine |
| `GET` | `/api/graph` | Liefert alle Knoten und Segmente des Leer-Straßennetzes | Keine |
| `GET` | `/api/grid` | Liefert das Standard-2D-Gitter mit Hindernissen | Keine |
| `POST` | `/api/route` | Einzelne Straßen-Route mit Timelapse-Events | `{"start_lat": float, "start_lon": float, "target_lat": float, "target_lon": float, "algorithm": string, "metric": string, "weight": float}` |
| `POST` | `/api/multi_route` | Vorberechnung aller Straßen-Algorithmen | `{"start_lat": float, "start_lon": float, "target_lat": float, "target_lon": float, "metric": string, "weight": float, "iterations": int}` |
| `POST` | `/api/benchmark` | Multi-Run Straßen-Benchmark (Warm-Up, GC-Isolation) | `{"start_lat": float, "start_lon": float, "target_lat": float, "target_lon": float, "metric": string, "weight": float, "iterations": int}` |
| `POST` | `/api/grid/custom_route` | Einzelne Gitter-Route mit benutzerdefinierten Wänden | `{"width": int, "height": int, "walls": [int], "start": [int, int], "target": [int, int], "algorithm": string, "weight": float}` |
| `POST` | `/api/grid/multi_route` | Vorberechnung aller Gitter-Algorithmen | `{"width": int, "height": int, "walls": [int], "start": [int, int], "target": [int, int], "weight": float, "iterations": int}` |
| `POST` | `/api/grid/benchmark` | Multi-Run Gitter-Benchmark | `{"width": int, "height": int, "walls": [int], "start": [int, int], "target": [int, int], "weight": float, "iterations": int}` |
| `GET` | `/api/nearest` | Ermittelt den nächstgelegenen Straßenknoten | Query-Params: `?lat=...&lon=...` |

---

## 8. Karten-Tile-Architektur (100 % Free & Open)

Um Wasserzeichen („API key required“) und Authentifizierungsabbrüche dauerhaft auszuschließen, verwendet das Frontend standardisierte, freie Tile-Server:
1. **Tag-Modus:** OpenStreetMap Deutschland (`https://tile.openstreetmap.de/{z}/{x}/{y}.png`)
   - Gehostet von FOSSGIS e.V., vollständig freier Zugriff.
   - Lokalisierte Beschriftung in deutscher Sprache, scharfe Darstellung des Straßennetzes von Leer.
2. **Nacht-Modus:** ArcGIS Canvas Dark Gray (`https://server.arcgisonline.com/ArcGIS/rest/services/Canvas/World_Dark_Gray_Base/MapServer/tile/{z}/{y}/{x}`)
   - Eleganter Twilight-Look ohne sichtbare Wasserzeichen.
3. **Satelliten-Modus:** ArcGIS World Imagery (`https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}`)
   - Hochauflösende Luftbilder ohne API-Key.
