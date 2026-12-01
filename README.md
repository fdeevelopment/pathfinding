# Pathfinding Benchmark & Timelapse Visualizer
### Seminarfach-Projekt: Experimenteller & Mathematischer Vergleich moderner Wegefindungsalgorithmen

Dieses Projekt vergleicht moderne Pfadfindungsalgorithmen auf einer interaktiven, kartenbasierten Oberfläche (OpenStreetMap Straßennetz von Leer, Ostfriesland) und einem interaktiven 2D-Gitter. Das System besteht aus einem performanten **Go-Backend** mit Nanosekunden-Präzision und einer modernen **Flutter-App** mit schrittweiser Timelapse-Animation und wissenschaftlichem Benchmark-Dashboard.

---

## 🚀 Enthaltene Algorithmen (7 Varianten)

| Algorithmus | Einsatzgebiet | Geschwindigkeits-Faktor | Findet immer den optimalen Weg? |
| :--- | :--- | :--- | :--- |
| **Dijkstra** | Allgemeine Graphen, 1-zu-Alle-Suche | $1\times$ *(Basis)* | **Ja** (Optimal) |
| **Bidirektionaler Dijkstra** | Straßengraphen & 2D-Gitter | $1{,}8\times \text{ bis } 3{,}5\times$ | **Ja** (Optimal mit exakter Abbruchbedingung) |
| **Standard A\*** | Allgemeine Wegfindung ohne Vorberechnung | $2\times \text{ bis } 8\times$ | **Ja** (Optimal mit zulässiger Heuristik) |
| **Bidirektionaler A\*** | Duale zielgerichtete Suche | $3\times \text{ bis } 15\times$ | **Ja** (Optimal mit symmetrischem Potential) |
| **Weighted A\*** ($w=2{,}5$) | Schnelle Näherung (Spiele, Robotik) | $8\times \text{ bis } 40\times$ | **Nein** (Bounded Suboptimal, $\le w \cdot \text{Opt}$) |
| **Jump Point Search (JPS)** | Gleichmäßige 2D-Gitter (Rasterkarten) | $15\times \text{ bis } 35\times$ | **Ja** (Optimal auf Uniform Grids, No-Corner-Cutting) |
| **Contraction Hierarchies (CH)** | Große Straßennetze (Navigationssysteme) | $800\times \text{ bis } 3.500\times$ | **Ja** (Optimal, benötigt Vorberechnung) |

---

## 📁 Projektstruktur

```
├── backend/                  # Hochleistungs-Go-Server (Port 8088)
│   ├── algorithms/           # Dijkstra (uni/bidi), A* (uni/bidi/weighted), JPS, CH
│   ├── benchmark/            # Fair Benchmarker mit Warm-Up & GC-Isolation
│   ├── data/                 # Reales OpenStreetMap-Straßennetz Leer (leer_real_osm.json)
│   ├── graph/                # Topologischer Straßengraph & 2D-Gitter mit Hindernissen
│   ├── server/               # REST API & CORS Middleware
│   ├── go.mod                # Go Modul-Definition
│   └── main.go               # Server-Einstiegspunkt
│
├── frontend/                 # Flutter-Anwendung (Web & Desktop)
│   ├── lib/
│   │   ├── models/           # Datenmodelle (PathResult, StepEvent, MultiRouteResponse)
│   │   ├── screens/          # MapScreen, BenchmarkDialog, MathInfoDialog, GridPainter
│   │   ├── services/         # ApiService (REST Client)
│   │   └── main.dart         # Flutter App Einstiegspunkt
│   └── test/                 # Automatisierte Widget- & Integrationstests
│
├── docs/                     # Umfassende wissenschaftliche Dokumentation
│   ├── 00_complete_documentation.md    # Vollständige Gesamtdokumentation (Master Paper)
│   ├── 01_mathematical_foundations.md  # Mathematische Formalisierung & Beweise
│   ├── 02_algorithm_comparison.md      # Systematische Gegenüberstellung
│   ├── 03_implementation_details.md   # Cache-Architektur, REST-API & Heap-Design
│   ├── 04_benchmarking_guide.md        # Methodik für faire Vergleiche & Messergebnisse
│   └── README.md                       # Dokumentations-Übersicht & Sitemap
│
├── run.sh                    # All-in-One Startskript
└── README.md                 # Projekt-Schnellübersicht
```

---

## ⚡ Schnellanleitung: Anwendung starten

Mit dem mitgelieferten Skript können Backend und Frontend gemeinsam gestartet werden:

```bash
./run.sh
```

Alternativ können die Komponenten separat gestartet werden:

### 1. Backend starten:

**Lokal via Go:**
```bash
export PATH="$HOME/development/go/bin:$PATH"
cd backend
go run main.go
```

**Oder als Docker-Container:**
```bash
# Mit Docker:
docker build -t pathfinding-backend .
docker run -d -p 8088:8088 --name pathfinding-backend pathfinding-backend

# Oder mit Docker Compose:
docker compose up -d
```
*API läuft auf `http://localhost:8088`.*

### 2. Frontend starten:
```bash
export PATH="$HOME/development/flutter/bin:$PATH"
cd frontend
flutter run -d chrome --web-port 3000
```
*Web-App öffnet sich unter `http://localhost:3000`.*

---

## 📊 Features & Wissenschaftliche Highlights

1. **Reales OpenStreetMap-Straßennetz (Leer, Ostfriesland):**
   - $8.508$ Knoten und $16.296$ Kanten mit echter Bounding Box (Lat $53{,}194$ bis $53{,}289$, Lon $7{,}368$ bis $7{,}519$).
   - Isolation der Largest Connected Component (LCC, $8.155$ voll verbundene Straßenknoten).
   - Berücksichtigung realistischer Geschwindigkeitsbegrenzungen (Autobahn $120\,\text{km/h}$ bis Spielstraße $10\,\text{km/h}$).
   - Umschaltbare Routing-Metriken: **Schnellste Route (Fahrzeit in Sekunden)** vs. **Kürzeste Route (Entfernung in Metern)**.

2. **Kartenansicht ohne API-Key-Zwang:**
   - 100 % freie, hochauflösende Rasterkacheln (OpenStreetMap DE, ArcGIS Canvas Dark, ArcGIS World Imagery).
   - Keine störenden Wasserzeichen („API key required“).
   - Präzise aerodynamische Vektor-Pins für Start- und Zielauswahl.

3. **Multi-Algorithmen-Timelapse & Auto-Play:**
   - Vorberechnung aller Algorithmen im Batch beim Klick auf *„Route berechnen“*.
   - Live-Umschaltung des Algorithmus in der schwebenden Progressbar während der laufenden Animation.
   - Automatische Neuausführung (Auto-Play) beim Algorithmenwechsel zur direkten visuellen Gegenüberstellung der Suchwellenausbreitung.

4. **Wissenschaftliches Benchmarking-Dashboard:**
   - Exakte Gegenüberstellung unter identischen Vorbedingungen (Warm-Up, GC-Isolation).
   - Modus-reine Einheiten: Gitter-Distanzen in **Kästchen / Zellen**; Straßen-Distanzen in **Metern / Sekunden**.
   - Ausgabe von Query-Latenz, besuchten Knoten, relaxierten Kanten, Pfadkosten und Speedup-Faktor.

5. **Wissenschaftliche Gesamtdokumentation in `docs/`:**
   - Master Paper: [`docs/00_complete_documentation.md`](docs/00_complete_documentation.md)
   - Mathematische Formalisierung & Beweise: [`docs/01_mathematical_foundations.md`](docs/01_mathematical_foundations.md)
   - Systematischer Vergleich: [`docs/02_algorithm_comparison.md`](docs/02_algorithm_comparison.md)
   - Architektur & REST-API: [`docs/03_implementation_details.md`](docs/03_implementation_details.md)
   - Messprotokolle & Methodik: [`docs/04_benchmarking_guide.md`](docs/04_benchmarking_guide.md)
