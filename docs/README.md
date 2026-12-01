# Vergleichende Analyse & Benchmark moderner Pfadfindungsalgorithmen
## Seminarfach-Dokumentation & Wissenschaftliche Ausarbeitung

Dieses Projekt umfasst die theoretische Untersuchung, mathematische Formalisierung, Implementierung in der Hochleistungssprache **Go** sowie die interaktive Visualisierung und das Benchmarking mittels einer modernen **Flutter**-Oberfläche auf echten Geodaten (OpenStreetMap / Straßengraph Leer) und regulären Gittern.

---

## Struktur der Dokumentation

Die Dokumentation ist modular in vier Fachkapitel sowie eine vollständige Gesamtausarbeitung unterteilt:

1. **[Gesamtdokumentation (Master Paper)](00_complete_documentation.md)**
   - Alle Kapitel in einem zusammenhängenden, druckreifen Dokument für das Seminarfach.

2. **[1. Mathematische Grundlagen & Algorithmenanalyse](01_mathematical_foundations.md)**
   - Graphformalismus $G = (V, E, w)$ und geodätische Metriken (Haversine-Formel).
   - Dijkstra-Algorithmus (Relaxation, Invariante, Optimalitätsbeweis).
   - Standard A\*-Algorithmus (Heuristik, Zulässigkeit, Konsistenz).
   - Weighted A\* (Bounded Suboptimality, $\epsilon$-Zulässigkeit).
   - Jump Point Search / JPS (Orthogonale & diagonale Pruning-Regeln, Forced Neighbors, No-Corner-Cutting).
   - Contraction Hierarchies / CH (Knotenkontraktion, Witness-Search, Bidirektionale Aufwärtssuche).
   - Bidirektionaler Dijkstra (Duale Suchfronten, korrekte Abbruchbedingung $\min f_f + \min f_b \ge \mu$).
   - Bidirektionaler A\* (Symmetrische Potentialfunktion nach Ikeda et al., reduzierte Kantengewichte).
   - Reale Geschwindigkeitsbegrenzungen & Routing-Metriken (Fahrzeit vs. Distanz, OSM Highway-Klassen).

3. **[2. Systematischer Algorithmenvergleich](02_algorithm_comparison.md)**
   - Umfassende Gegenüberstellung aller 7 Algorithmenvarianten in einer Master-Tabelle.
   - Strikte Trennung: Straßengraph (Leer, Ostfriesland) vs. 2D-Gitter (Uniform Grid).
   - Warum JPS nur auf regulären Gittern und CH nur auf vorberechneten Straßengraphen sinnvoll ist.
   - Einheitenkonvention: Distanzen auf Straßen in Metern / Sekunden; auf dem Gitter in Kästchen / Zellen.

4. **[3. Architektur & Implementierungsdetails](03_implementation_details.md)**
   - Systemarchitektur: Go-Backend (`localhost:8088`) und Flutter-Frontend (`localhost:3000`).
   - Reales OpenStreetMap-Straßennetz von Leer: 8.508 Knoten, 16.296 Kanten, Largest Connected Component (8.155 Knoten).
   - Cache-lokale Datenstrukturen in Go (Flat Adjacency CSR, 4-Way Min-Heap, Spatial Grid Index).
   - Eindeutiger Sentinel `graph.NoNode = math.MaxUint32` zur Beseitigung von Luftlinien-Sprüngen.
   - Multi-Algorithmen-Pipeline: Parallele Vorberechnung auf Knopfdruck und Live-Umschaltung im Timelapse-Player.
   - Vollständige REST-API-Spezifikation (10 Endpunkte).
   - Kachel-Architektur: 100 % freie Tiles (OpenStreetMap DE, ArcGIS Canvas Dark, ArcGIS Satellit) ohne API-Key.

5. **[4. Benchmarking-Methodik & Messprotokolle](04_benchmarking_guide.md)**
   - Kriterien für faire, reproduzierbare Vergleiche unter identischen Vorbedingungen ("Apples-to-Apples").
   - Messung von Nanosekunden-Laufzeiten, expandierten Knoten, Kanten-Relaxationen und Pfadkosten.
   - Eliminierung von CPU-Cache- und Garbage-Collection-Einflüssen (Warm-Up, manuelle `runtime.GC()`).
   - Empirische Messergebnisse und vergleichende Analyse für Straßengraph und 2D-Gitter.
