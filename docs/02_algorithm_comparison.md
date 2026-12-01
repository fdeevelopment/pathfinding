# Systematischer Algorithmenvergleich

---

## 1. Vergleichende Übersichtstabelle aller implementierten Algorithmen

Die folgende Tabelle fasst die theoretischen und experimentellen Eigenschaften aller sieben implementierten Algorithmenvarianten zusammen:

| Algorithmus | Modus (Straßen / Gitter) | Geschwindigkeitsfaktor (ca.) | Findet optimalen Weg? | Zeitkomplexität (Query) | Vorberechnung (Preprocessing) | Heap-Nutzung / Overhead |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Dijkstra (Standard)** | Beide | $1\times$ *(Basis-Referenz)* | **Ja** (Streng optimal) | $\mathcal{O}(|E| + |V| \log |V|)$ | Keine ($0\,\text{ms}$) | Maximal (alle Isochronen-Knoten) |
| **Bidirektionaler Dijkstra** | Beide | $1{,}8\times \text{ bis } 3{,}5\times$ | **Ja** (Streng optimal) | $\mathcal{O}(|E| + |V| \log |V|)$ | Keine ($0\,\text{ms}$) | $2\times$ Heaps, halber Radius $\to$ halbe Fläche |
| **Standard A\*** | Beide | $2\times \text{ bis } 8\times$ | **Ja** (mit zulässiger Heuristik) | $\mathcal{O}(|E| + |V| \log |V|)$ | Keine ($0\,\text{ms}$) | Ellipsenförmig verengte Suchfront |
| **Bidirektionaler A\*** | Beide | $3\times \text{ bis } 15\times$ | **Ja** (mit symmetrischem Potential) | $\mathcal{O}(|E| + |V| \log |V|)$ | Keine ($0\,\text{ms}$) | Zwei aufeinander zulaufende Tropfen |
| **Weighted A\*** ($w = 2{,}5$) | Beide | $8\times \text{ bis } 40\times$ | **Nein** (Bounded $\le w \cdot \text{Opt}$) | $\mathcal{O}(|E| + |V| \log |V|)$ | Keine ($0\,\text{ms}$) | Stark fokussierter Strahl, minimale Heaps |
| **Jump Point Search (JPS)** | **Nur 2D-Gitter** | $15\times \text{ bis } 35\times$ *(ggü. Grid A\*)* | **Ja** (Streng optimal auf Raster) | $\mathcal{O}(|E_{\text{JPS}}| + |V_{\text{JPS}}| \log |V_{\text{JPS}}|)$ | Keine ($0\,\text{ms}$) | Minimal (nur Jump Points im Heap) |
| **Contraction Hierarchies (CH)** | **Nur Straßennetz** | $800\times \text{ bis } 3.500\times$ | **Ja** (Streng optimal nach Unpack) | $\mathcal{O}(\log |V|)$ | **Ja** (Knotenkontraktion & Shortcuts) | Nur wenige hundert Kanten in $E^\uparrow / E^\downarrow$ |

---

## 2. Modus-spezifische Gegenüberstellung & Trennung

Ein zentrales wissenschaftliches Kriterium des Projekts ist die strikte Trennung der beiden Betriebsmodi, da Algorithmen auf unterschiedlichen Topologien unterschiedliche Annahmen treffen:

### Modus 1: Reales Straßennetz (Leer, Ostfriesland)
- **Topologie:** Gerichteter, unregelmäßiger Graph mit $8.508$ Knoten und $16.296$ Kanten.
- **Kantengewichte:** Realistische Geschwindigkeitsbegrenzungen (Fahrzeit in Sekunden) oder reale Haversine-Bogenlängen (Distanz in Metern).
- **Einheiten im Benchmark:** Distanz strikt in **Metern [m]**, Reisezeit in **Sekunden [s]**.
- **Algorithmen im Modus:**
  - Dijkstra (Unidirektional & Bidirektional)
  - A\* (Standard, Bidirektional, Weighted)
  - Contraction Hierarchies (CH)
- **Warum kein JPS auf Straßen?**
  Jump Point Search basiert auf der Pruning-Regel symmetrischer Rasterfelder (horizontale, vertikale und $45^\circ$-diagonale Nachbarn). In einem topologischen Straßengraph schneiden sich Kanten unter beliebigen Winkeln und mit inhomogenen Gewichten. Es gibt keine geometrische Achsensymmetrie, die ein Überspringen von Straßen ohne Vorberechnung mathematisch rechtfertigt.

### Modus 2: 2D-Gitter (Uniform Grid Playground)
- **Topologie:** Gleichmäßiges Raster ($80 \times 80 = 6.400$ Zellen) mit interaktiv zeichbaren Hindernissen (Wände, Labyrinthe).
- **Kantengewichte:** Einheitliche Schrittkosten (orthogonal $= 1{,}0$, diagonal $= \sqrt{2} \approx 1{,}414$).
- **Einheiten im Benchmark:** Distanz strikt in **Kästchen / Zellen** (nicht fälschlicherweise in Metern).
- **Algorithmen im Modus:**
  - Dijkstra (Unidirektional & Bidirektional)
  - A\* (Standard, Bidirektional, Weighted)
  - Jump Point Search (JPS)
- **Warum kein Contraction Hierarchies auf dem Gitter?**
  Auf einem regulären 2D-Gitter beträgt der durchschnittliche Knotengrad 8. Die Kontraktion eines Knotens erfordert die Überprüfung von bis zu $8 \times 7 = 56$ Kantenpaaren. Da es auf einem Gitter keine "Fernstraßen" oder Hierarchiestufen gibt (jeder Punkt ist topologisch gleichwertig), explodiert die Anzahl der Shortcuts (Fill-In-Kanten), wodurch CH auf uniformen Gittern ineffizient wird. Hier ist JPS das mathematisch überlegene Paradigma.

---

## 3. Detaillierte Analyse nach Kriterien

### A. Suchraumausdehnung (Knotenexploration)
- **Dijkstra:** Breitet sich kreisförmig in alle Himmelsrichtungen aus. Bei einem Ziel im Nordosten expandiert Dijkstra genauso viele Knoten im Südwesten, die sich vom Ziel entfernen.
- **Bidirektionaler Dijkstra:** Startet zwei Halbkreise. Beide treffen sich in der Mitte. Die Gesamtfläche beträgt nur etwa $50\,\%$ der Fläche des großen Kreises.
- **A\*:** Durch die Heuristik $f(n) = g(n) + h(n)$ expandiert A\* vorrangig in Richtung des Ziels. Der Suchraum deformiert sich zu einer Ellipse.
- **Bidirektionaler A\*:** Zwei schmale Keulen bewegen sich aufeinander zu. Sobald sich die Fronten berühren und die Potentialschranke erreicht ist, stoppt die Suche sofort.
- **Weighted A\* ($w > 1$):** Der Suchkegel verengt sich zu einer schmalen Nadel. Der Algorithmus verwirft fast alle seitlichen Verzweigungen und erreicht das Ziel mit einem Bruchteil der Knotenbesuche.
- **JPS:** Besucht nur Zellen, an denen ein Hindernis die freie Sicht blockiert (Forced Neighbors) oder an denen eine Richtungsänderung zwingend nötig ist. Auf freien Flächen beträgt die Anzahl der Heap-Operationen nahezu Null.
- **Contraction Hierarchies:** Sucht entlang der vorberechneten Ranghierarchie ausschließlich "bergauf" ($E^\uparrow$ und $E^\downarrow$). Dadurch werden selbst bei diagonalen Querungen durch ganz Leer nur wenige Dutzend Knoten berührt.

### B. Optimalität vs. Näherung
- **Streng optimal ($100{,}0\,\%$):**
  Dijkstra (uni & bidi), A\* (uni & bidi), JPS und Contraction Hierarchies garantieren ausnahmslos den mathematisch kürzesten Pfad.
- **Bounded Suboptimal ($\le w \cdot \text{Opt}$):**
  Weighted A\* liefert bei $w = 2{,}5$ typischerweise Pfadlängen zwischen $100{,}0\,\%$ und $103{,}5\,\%$ des Optimums, bleibt aber mathematisch garantiert unter $250\,\%$ der Minimalkosten.

### C. Laufzeit- und Speicheraufwand
1. **Laufzeit ohne Vorberechnung:**
   $$\text{JPS / WA\*} \ll \text{Bidi A\*} < \text{A\*} < \text{Bidi Dijkstra} \ll \text{Dijkstra}$$
2. **Laufzeit mit Vorberechnung:**
   $$\text{Contraction Hierarchies} \lll \text{Alle Algorithmen ohne Vorberechnung}$$
   CH erreicht auf dem Straßengraphen Latenzen unter **$0{,}05\,\text{ms}$** ($50\,\mu\text{s}$), während Dijkstra auf derselben Strecke **$3\,\text{ms}$** bis **$8\,\text{ms}$** benötigt (Faktor $100\times$ bis $1.000\times$).
