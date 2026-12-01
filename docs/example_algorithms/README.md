# Minimal-Beispiele aller 7 Wegefindungs-Algorithmen (Go)

Dieser Ordner enthält **stark vereinfachte, präsentationsfertige Go-Versionen** aller 7 Algorithmen aus diesem Projekt.

Im Vergleich zum echten Backend (`backend/algorithms/`) wurden hier alle technischen Extras bewusst weggelassen (keine Zeitmessung, keine Speicher-Statistik, kein Timelapse-Player, kein komplexer Binär-Heap). So bleibt pro Datei wirklich nur der **Kern des jeweiligen Algorithmus** übrig – ideal für Folien, Handouts oder Live-Demos.

## Übersicht

| Datei | Algorithmus | Kern-Idee in einem Satz | Optimal? |
| :--- | :--- | :--- | :--- |
| [01_dijkstra.go](./01_dijkstra.go) | **Dijkstra** | Wasserwelle vom Start – prüft immer den aktuell kürzesten Ort. | Ja |
| [02_bidirectional_dijkstra.go](./02_bidirectional_dijkstra.go) | **Bidirektionaler Dijkstra** | Zwei Wasserwellen laufen gleichzeitig von Start und Ziel aufeinander zu. | Ja |
| [03_astar.go](./03_astar.go) | **Standard A\*** | Dijkstra mit Luftlinien-Kompass (`f = g + h`). | Ja |
| [04_bidirectional_astar.go](./04_bidirectional_astar.go) | **Bidirektionaler A\*** | Zwei Suchtrupps mit Kompass laufen aufeinander zu. | Ja |
| [05_weighted_astar.go](./05_weighted_astar.go) | **Weighted A\*** | Ungeduldiger A\* (`f = g + w·h`): extrem schnell, evtl. kleine Umwege. | Nein (≤ w·Opt) |
| [06_jps.go](./06_jps.go) | **Jump Point Search (JPS)** | Sprintet auf 2D-Gittern durch leere Flure und stoppt nur an Ecken. | Ja |
| [07_contraction_hierarchies.go](./07_contraction_hierarchies.go) | **Contraction Hierarchies (CH)** | Kürzt Nebenstraßen vorab durch Shortcuts weg und sucht nur noch „bergauf“. | Ja |

## Ausführen

Jede Datei ist ein eigenständiges Go-Programm mit eingebautem Mini-Beispiel und kann direkt gestartet werden:

```bash
go run docs/example_algorithms/01_dijkstra.go
go run docs/example_algorithms/02_bidirectional_dijkstra.go
go run docs/example_algorithms/03_astar.go
go run docs/example_algorithms/04_bidirectional_astar.go
go run docs/example_algorithms/05_weighted_astar.go
go run docs/example_algorithms/06_jps.go
go run docs/example_algorithms/07_contraction_hierarchies.go
```
