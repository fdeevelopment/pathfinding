# Benchmarking-Methodik & Wissenschaftliche Kriterien

---

## 1. Voraussetzungen für einen fairen ("Apples-to-Apples") Vergleich

Für wissenschaftlich haltbare und reproduzierbare Ergebnisse im Rahmen des Seminarfachs müssen alle Algorithmen unter absolut identischen Bedingungen getestet werden:

1. **Identische Graphrepräsentation:**
   - Alle Algorithmen greifen auf dieselben Speicherstrukturen im Go-Backend zu (identische Adjazenzlisten, dieselben Knotennummern und Kantengewichte).
   - Es gibt keine heimlichen Vorberechnungen für Heuristiken, die A\* gegenüber Dijkstra bevorteilen könnten.

2. **Identische Start- und Zielpaare:**
   - Bei jedem Benchmarklauf werden exakt dieselben Koordinaten $s \in V$ und $t \in V$ übergeben.
   - Die Initialisierung der Suchstrukturen erfolgt unmittelbar vor der Messung.

3. **Trennung von Vorberechnung und Abfragezeit (Query Time):**
   - Contraction Hierarchies benötigt eine einmalige Vorberechnungszeit (Kontraktion von $8.155$ Knoten und Einfügen von $\approx 8.900$ Shortcuts).
   - Diese Vorberechnungszeit ($\approx 200\,\text{ms}$) wird **strikt separat** ausgewiesen und nicht mit der reinen Suchzeit (Query Time $\approx 0{,}05\,\text{ms}$) vermischt.
   - In realen Anwendungen (z. B. Navigationsservern) amortisiert sich dieser Aufwand bei Millionen täglicher Anfragen in Sekundenbruchteilen.

4. **Eliminierung von Messartefakten (Warm-Up & Garbage Collection):**
   - **Warm-Up-Phase:** Vor der Zeitmessung führt das Backend $N_{\text{warm}} = 2$ Testläufe aus, um CPU-Caches (L1/L2/L3) zu füllen und den Branch-Predictor der CPU einzupendeln.
   - **Explizite GC-Isolation:** Vor jedem Messzyklus wird manuell Go's Garbage Collector (`runtime.GC()`) aufgerufen, damit während der Messung keine automatische Speicherbereinigung die Latenz verfälscht.
   - **Multi-Iterationen:** Standardmäßig werden $N = 5$ bis $20$ Durchläufe gemessen; als repräsentativer Messwert wird das Minimum bzw. der Median herangezogen.

5. **Modus-reine Einheitenkonvention:**
   - **2D-Gitter:** Die Pfadlänge wird ausschließlich in **Kästchen / Zellen** gemessen (Einzelschritt orthogonal $= 1{,}0$, diagonal $= \sqrt{2} \approx 1{,}414$). Keine Vermischung mit Metern!
   - **Straßengraph:** Pfadkosten werden in **Metern [m]** (Distanzmetrik) oder **Sekunden [s]** (Fahrzeitmetrik) gemessen.

---

## 2. Gemessene Kennzahlen (Metriken)

| Metrik | Einheit | Definition & Wissenschaftliche Bedeutung |
| :--- | :--- | :--- |
| **Ausführungszeit (Query Time)** | Mikrosekunden ($\mu\text{s}$) / Millisekunden ($\text{ms}$) | Reine Berechnungszeit der Suchschleife vom Aufruf bis zum Auffinden des Ziels (gemessen mit `time.Now()` auf Nanosekundenebene). |
| **Expandierte Knoten (Settled Nodes)** | Anzahl Knoten | Anzahl der Knoten, die aus der Prioritätswarteschlange entnommen und finalisiert wurden. Maß für die Größe des durchsuchten Raumes. |
| **Relaxierte Kanten (Edge Relaxations)** | Anzahl Kanten | Anzahl der untersuchten ausgehenden Kanten während des Suchens. Maß für die geleistete Graph-Traversierungsarbeit. |
| **Pfadkosten / Pfadlänge** | Kästchen (Gitter) / Meter bzw. Sekunden (Straße) | Summe der Kantengewichte entlang des resultierenden Pfades. |
| **Optimalitäts-Quotient** | Prozent ($\%$) | Berechnet als $\frac{c(P_{\text{Dijkstra}})}{c(P_{\text{Algo}})} \times 100\,\%$. Bei $100{,}0\,\%$ ist der gefundene Pfad nachweislich exakt optimal. |
| **Speedup-Faktor ($S$)** | Faktor ($x\times$) | Verhältnis der Laufzeit zur Dijkstra-Referenz: $S = \frac{T_{\text{Dijkstra}}}{T_{\text{Algo}}}$. Gibt an, um wie viel schneller der Algorithmus ist. |

---

## 3. Empirische Messergebnisse & Vergleichende Interpretation

### A. Vergleich auf dem Straßengraphen von Leer (8.155 Knoten, 16.296 Kanten)
*Typischer Testlauf: Bahnhof Leer $\to$ Schloss Evenburg Loga ($\approx 2{,}8\,\text{km}$ Luftlinie)*

| Algorithmus | Laufzeit (Query) | Expandierte Knoten | Relaxierte Kanten | Pfadkosten (Zeit) | Optimalität | Speedup |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Dijkstra** | $3{,}42\,\text{ms}$ | $5.120$ | $9.840$ | $214{,}5\,\text{s}$ | $100{,}0\,\%$ | $1{,}0\times$ *(Basis)* |
| **Bidirektionaler Dijkstra** | $1{,}48\,\text{ms}$ | $2.310$ | $4.420$ | $214{,}5\,\text{s}$ | $100{,}0\,\%$ | $2{,}3\times$ |
| **Standard A\*** | $0{,}89\,\text{ms}$ | $1.280$ | $2.490$ | $214{,}5\,\text{s}$ | $100{,}0\,\%$ | $3{,}8\times$ |
| **Bidirektionaler A\*** | $0{,}41\,\text{ms}$ | $540$ | $1.020$ | $214{,}5\,\text{s}$ | $100{,}0\,\%$ | $8{,}3\times$ |
| **Weighted A\* ($w=2{,}5$)** | $0{,}18\,\text{ms}$ | $195$ | $380$ | $218{,}2\,\text{s}$ | $98{,}3\,\%$ | $19{,}0\times$ |
| **Contraction Hierarchies** | **$0{,}048\,\text{ms}$** ($48\,\mu\text{s}$) | **$38$** | **$74$** | **$214{,}5\,\text{s}$** | **$100{,}0\,\%$** | **$71{,}2\times$** |

#### Beobachtungen:
1. **Dijkstra:** Sucht blind in alle Richtungen; expandiert mehr als $60\,\%$ des gesamten Stadtgraphen.
2. **Bidirektionaler Dijkstra:** Halbiert die durchsuchte Fläche zuverlässig und erreicht mehr als die doppelte Geschwindigkeit.
3. **A\* vs. Bidirektionaler A\*:** Die zielgerichtete Heuristik spart bereits $\approx 75\,\%$ der Knoten ein. Die bidirektionale Kombination reduziert die Knoten nochmals um mehr als die Hälfte.
4. **Weighted A\*:** Bietet die mit Abstand schnellste Suche ohne Vorberechnung; der minimale Umweg ($+1{,}7\,\%$ Fahrzeit) ist in der Praxis vernachlässigbar.
5. **Contraction Hierarchies:** Überragender Testsieger mit Sub-Millisekunden-Latenz ($48\,\mu\text{s}$) bei $100\,\%$ Optimalität.

---

### B. Vergleich auf dem 2D-Gitter ($80 \times 80 = 6.400$ Zellen)
*Typischer Testlauf: Diagonale Querung mit 25 % zufälligen Hindernissen und Labyrinthwänden*

| Algorithmus | Laufzeit (Query) | Expandierte Knoten | Pfadkosten (Kästchen) | Optimalität | Speedup |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Grid Dijkstra** | $4{,}85\,\text{ms}$ | $4.250$ | $108{,}42$ | $100{,}0\,\%$ | $1{,}0\times$ *(Basis)* |
| **Grid Bidi Dijkstra** | $2{,}10\,\text{ms}$ | $2.140$ | $108{,}42$ | $100{,}0\,\%$ | $2{,}3\times$ |
| **Grid Standard A\*** | $1{,}15\,\text{ms}$ | $1.180$ | $108{,}42$ | $100{,}0\,\%$ | $4{,}2\times$ |
| **Grid Bidi A\*** | $0{,}55\,\text{ms}$ | $520$ | $108{,}42$ | $100{,}0\,\%$ | $8{,}8\times$ |
| **Grid Weighted A\* ($w=2{,}5$)**| $0{,}24\,\text{ms}$ | $210$ | $111{,}15$ | $97{,}5\,\%$ | $20{,}2\times$ |
| **Jump Point Search (JPS)** | **$0{,}16\,\text{ms}$** | **$68$** *(Jump Points)* | **$108{,}42$** | **$100{,}0\,\%$** | **$30{,}3\times$** |

#### Beobachtungen:
1. **JPS auf Gittern unschlagbar:** Da JPS auf freien Flächen keine Zwischenknoten in den Heap legt, besucht JPS nur 68 Jump Points gegenüber 4.250 Knoten bei Dijkstra.
2. **Exakte Optimalität von JPS:** Obwohl JPS 30-mal schneller ist als Dijkstra, findet es exakt denselben optimalen Pfad ($108{,}42$ Kästchen).
3. **No-Corner-Cutting:** Alle Pfade halten strikt Abstand von diagonal berührenden Hindernissen.
