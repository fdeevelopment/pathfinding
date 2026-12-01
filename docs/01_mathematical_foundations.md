# Mathematische Grundlagen & Algorithmenanalyse

---

## 1. Formaler Graphbegriff und Metriken

Ein Straßennetz oder Wegfindungsnetzwerk wird mathematisch als gerichteter, gewichteter Graph modelliert:
$$G = (V, E, w)$$

wobei:
- $V = \{v_1, v_2, \dots, v_n\}$ die endliche Menge der Knoten (Vertices / Kreuzungen / Wegpunkte) ist mit $|V| = n$.
- $E \subseteq V \times V$ die Menge der gerichteten Kanten (Edges / Straßenabschnitte) ist mit $|E| = m$.
- $w: E \to \mathbb{R}^+$ die Gewichtsfunktion (Kostenfunktion, z. B. Distanz in Metern oder Reisezeit in Sekunden) darstellt. Für alle $e \in E$ gilt streng $w(e) > 0$.

Ein Pfad $P$ von einem Startknoten $s \in V$ zu einem Zielknoten $t \in V$ ist eine Sequenz von Knoten:
$$P = \langle v_0, v_1, v_2, \dots, v_k \rangle \quad \text{mit } v_0 = s, \; v_k = t \text{ und } (v_{i-1}, v_i) \in E \; \forall i \in \{1, \dots, k\}$$

Die Gesamtkosten $c(P)$ des Pfades sind definiert als die Summe der Kantengewichte:
$$c(P) = \sum_{i=1}^k w(v_{i-1}, v_i)$$

Das **Kürzeste-Wege-Problem (Single-Source Shortest Path, SSSP)** bzw. **Punkt-zu-Punkt-Problem (P2P)** besteht darin, einen Pfad $P^*$ zu finden, sodass gilt:
$$c(P^*) = \mu(s, t) = \min_{P \in \mathcal{P}(s, t)} c(P)$$
wobei $\mathcal{P}(s, t)$ die Menge aller Pfade von $s$ nach $t$ bezeichnet. Existiert kein Pfad, gilt $\mu(s, t) = \infty$.

### Geodätische Metrik: Haversine-Formel
Auf einer realen Karte werden Knoten $v \in V$ durch sphärische Koordinaten (Breitengrad $\phi$, Längengrad $\lambda$) in Radiant definiert. Der Großkreisabstand $d_{\text{hav}}(u, v)$ auf einer Kugel mit Erdradius $R \approx 6.371.000\,\text{m}$ lautet:

$$d_{\text{hav}}(u, v) = 2R \cdot \arcsin\left(\sqrt{\sin^2\left(\frac{\Delta \phi}{2}\right) + \cos(\phi_u) \cos(\phi_v) \sin^2\left(\frac{\Delta \lambda}{2}\right)}\right)$$
mit $\Delta \phi = \phi_v - \phi_u$ und $\Delta \lambda = \lambda_v - \lambda_u$.

$d_{\text{hav}}$ erfüllt die Axiome einer Metrik im $\mathbb{R}^2$:
1. Positivität: $d(u, v) \ge 0$ und $d(u, v) = 0 \iff u = v$
2. Symmetrie: $d(u, v) = d(v, u)$
3. Dreiecksungleichung: $d(u, w) \le d(u, v) + d(v, w)$

---

## 2. Dijkstra-Algorithmus (1959)

### Mathematisches Prinzip & Invarianten
Der Dijkstra-Algorithmus ermittelt den kürzesten Pfad durch schrittweise Expansion einer Menge abgerechneter/abgeschlossener Knoten $S \subset V$ (Settled Set).

- $d[v]$: Aktuelle obere Schranke der Distanz $\mu(s, v)$. Zu Beginn: $d[s] = 0$ und $d[v] = \infty$ für alle $v \ne s$.
- $Q$: Min-Prioritätswarteschlange, geordnet nach $d[v]$.
- $\pi[v]$: Vorgängerknoten auf dem bisher kürzesten Pfad.

#### Die Relaxationsoperation
Für eine Kante $e = (u, v) \in E$ mit Gewicht $w(u, v)$ ist die Kantenrelaxation definiert als:
$$\text{relax}(u, v): \quad \text{falls } d[u] + w(u, v) < d[v] \implies \begin{cases} d[v] \leftarrow d[u] + w(u, v) \\ \pi[v] \leftarrow u \\ \text{decrease-key}(Q, v, d[v]) \end{cases}$$

#### Hauptinvariante & Optimalitätsbeweis (Skizze)
**Invariante:** Für jeden Knoten $u \in S$, der aus der Prioritätswarteschlange $Q$ entnommen wird, gilt exakt $d[u] = \mu(s, u)$.

*Beweis per vollständiger Induktion:*
- *Induktionsanfang:* Vor der ersten Extraktion ist $S = \emptyset$. Der erste entnommene Knoten ist $s$ mit $d[s] = 0 = \mu(s, s)$ (da alle Kantengewichte positiv sind).
- *Induktionsschritt:* Angenommen, für alle bisherigen Knoten in $S$ gilt $d = \mu$. Sei $u$ der nächste Knoten mit minimalem $d[u]$ in $Q$. Angenommen, $d[u] > \mu(s, u)$. Dann existiert ein echter kürzester Pfad $P^*$ von $s$ nach $u$. Sei $(x, y)$ die erste Kante auf $P^*$, die $S$ verlässt ($x \in S, y \notin S$).
Da $x \in S$, wurde $(x, y)$ bereits relaxiert, womit $d[y] = \mu(s, y) \le \mu(s, u) < d[u]$ gilt. Da $y \in Q$, hätte der Min-Heap jedoch $y$ vor $u$ liefern müssen, da $d[y] < d[u]$. Dies ist ein Widerspruch zur gierigen Wahl von $u$. Folglich muss $d[u] = \mu(s, u)$ gelten. $\square$

### Komplexität
- Zeit: $\mathcal{O}(|E| + |V| \log |V|)$ mit Fibonacci-Heap bzw. $\mathcal{O}((|E| + |V|) \log |V|)$ mit binärem Min-Heap.
- Raum: $\mathcal{O}(|V|)$ zur Speicherung von Distanzen, Vorgängern und Heap-Indizes.

---

## 3. Standard A\*-Algorithmus (Hart, Nilsson, Raphael 1968)

### Formulierung
A\* erweitert Dijkstra durch eine zielgerichtete Heuristikfunktion $h: V \to \mathbb{R}^+_0$, die die verbleibenden Restkosten vom Knoten $n$ zum Ziel $t$ abschätzt.

Die Bewertungsfunktion $f(n)$ lautet:
$$f(n) = g(n) + h(n)$$
wobei:
- $g(n) = d[n]$ die bisherigen tatsächlichen Kosten vom Startknoten $s$ zu $n$ sind.
- $h(n)$ die geschätzten Kosten von $n$ zum Ziel $t$ sind ($h(t) = 0$).

Die Min-Prioritätswarteschlange priorisiert Knoten nach aufsteigendem $f(n)$.

### Zulässigkeit (Admissibility)
Eine Heuristik $h$ heißt **zulässig (admissible)**, wenn sie die tatsächlichen Restkosten niemals überschätzt:
$$\forall v \in V: \quad 0 \le h(v) \le h^*(v) = \mu(v, t)$$

*Theorem:* Ist $h$ zulässig, garantiert A\* stets das Finden eines optimalen Pfades ($c(P) = \mu(s, t)$).

### Konsistenz / Monotonie (Consistency)
Eine Heuristik $h$ heißt **konsistent (monoton)**, wenn für jede Kante $(u, v) \in E$ die Dreiecksungleichung bezüglich der Restkostenschätzung gilt:
$$h(u) \le w(u, v) + h(v) \quad \text{und} \quad h(t) = 0$$

*Eigenschaft:* Ist $h$ konsistent, so ist $f(n)$ entlang jedes Pfades monoton nicht-fallend:
$$f(v) = g(v) + h(v) = g(u) + w(u, v) + h(v) \ge g(u) + h(u) = f(u)$$
Daraus folgt unmittelbar: Sobald ein Knoten $v$ aus $Q$ expandiert wird, ist $g(v) = \mu(s, v)$ garantiert optimal. Kein Knoten muss mehrfach geöffnet werden (kein Re-Opening nötig).

*Geodätische Konsistenz:* Da $d_{\text{hav}}$ eine Metrik ist, gilt $d_{\text{hav}}(u, t) \le d_{\text{hav}}(u, v) + d_{\text{hav}}(v, t) \le w(u, v) + d_{\text{hav}}(v, t)$ (unter der Voraussetzung, dass Kantengewichte durch Maximalgeschwindigkeiten bzw. Luftlinie nach unten beschränkt sind).

---

## 4. Weighted A\* (WA\* - Pohl 1970)

### Mathematische Definition
Weighted A\* modifiziert die Bewertungsfunktion durch einen Gewichtungsfaktor $w > 1$ (auch bezeichnet als Heuristik-Gewicht $\epsilon$ bzw. $w$):
$$f_w(n) = g(n) + w \cdot h(n) \quad \text{mit } w \ge 1.0$$

Alternativ kann dies normiert dargestellt werden als:
$$f'_w(n) = (1 - \alpha) g(n) + \alpha h(n) \quad \text{mit } \alpha \in [0.5, 1)$$

### Bounded Suboptimality ($\epsilon$-Zulässigkeit)
Weighted A\* opfert die strikte Optimalität zugunsten einer drastischen Reduktion des Suchraums (weniger expandierte Knoten).

*Theorem (Suboptimalitätsschranke):*
Ist $h(n)$ eine zulässige Heuristik und liefert Weighted A\* mit Gewicht $w$ einen Pfad $P$, so weichen die Kosten $c(P)$ höchstens um den Faktor $w$ vom optimalen Pfad $P^*$ ab:
$$c(P) \le w \cdot c(P^*)$$

*Beweisansatz:*
Sei $n$ der erste unvollständig expandierte Knoten auf einem echten Optimalpfad $P^*$ in der Prioritätswarteschlange zum Zeitpunkt der Terminierung (wenn das Ziel $t$ extrahiert wird).
Wegen der Extraktionsreihenfolge gilt:
$$f_w(t) \le f_w(n)$$
Da $h(t) = 0$, ist $f_w(t) = g(t) + w \cdot 0 = c(P)$.
Für Knoten $n$ auf dem Optimalpfad gilt $g(n) = g^*(n)$ und:
$$f_w(n) = g(n) + w \cdot h(n) \le g^*(n) + w \cdot h^*(n) \le w \cdot (g^*(n) + h^*(n)) = w \cdot c(P^*)$$
Daraus folgt direkt:
$$c(P) = f_w(t) \le f_w(n) \le w \cdot c(P^*) \quad \square$$

### Geometrische Interpretation
Für $w = 1$ verhält sich WA\* wie Standard A\*. Für $w \to \infty$ nähert sich WA\* der reinen gierigen Best-First-Suche (Greedy BFS). Durch $w > 1$ wird die Suchfront ellipsenförmig verengt und fokussiert wie ein "Scheinwerferstrahl" direkt auf das Ziel.

---

## 5. Jump Point Search (JPS - Harabor & Grastien 2011)

### Problemkontext
Auf gleichförmigen 2D-Gittern (Uniform Cost Grids) erzeugt A\* immense Redundanz: Es existieren astronomisch viele symmetrische Pfade gleicher Länge zwischen zwei Punkten. Standard A\* fügt jeden einzelnen Zwischenschritt in die Prioritätswarteschlange ein.

JPS eliminiert diese Symmetrien vollständig, ohne Heuristiken zu verfälschen, indem Zwischenknoten übersprungen ("gejumpt") werden, bis ein sogenannter **Jump Point** erreicht wird.

### Pruning-Regeln
Sei $x$ der aktuelle Knoten, der von seinem Vorgänger $p(x)$ erreicht wurde.
Die Nachbarschaft $N(x)$ wird partitioniert in:
1. **Natürliche Nachbarn (Natural Neighbors):** Knoten, die von $p(x)$ aus schneller über $x$ als über einen alternativen Pfad ohne $x$ erreicht werden können.
2. **Erzwungene Nachbarn (Forced Neighbors):** Knoten, die aufgrund eines Hindernisses (Wand / Nicht begehbare Zelle) nur dann optimal erreicht werden können, wenn der Pfad zwingend über $x$ abbiegt.

#### 1. Orthogonale Bewegung (z. B. Richtung Osten):
- Vorgänger $p(x) = (x_1 - 1, x_2)$, aktueller Knoten $x = (x_1, x_2)$.
- Natürlicher Nachbar: Nur $(x_1 + 1, x_2)$ (geradeaus weiter).
- Erzwungene Nachbarn entstehen, wenn eine Nachbarzelle blockiert ist:
  - Ist $(x_1, x_2 + 1)$ ein Hindernis und $(x_1 + 1, x_2 + 1)$ frei, dann ist $(x_1 + 1, x_2 + 1)$ ein *Forced Neighbor*.
  - Ist $(x_1, x_2 - 1)$ ein Hindernis und $(x_1 + 1, x_2 - 1)$ frei, dann ist $(x_1 + 1, x_2 - 1)$ ein *Forced Neighbor*.

#### 2. Diagonale Bewegung (z. B. Richtung Nordost):
- Natürliche Nachbarn: Norden $(x_1, x_2 + 1)$, Osten $(x_1 + 1, x_2)$, Nordost $(x_1 + 1, x_2 + 1)$.
- Rekursiver Jump: Bei einem diagonalen Schritt springt der Algorithmus zunächst rekursiv orthogonal in die Komponenten (Norden und Osten). Findet eine der orthogonalen Rekursionen einen Jump Point, so wird der diagonale Knoten selbst zum Jump Point.

### Optimalität von JPS
*Theorem:* Jump Point Search findet auf regulären Gittern nachweislich exakt denselben optimalen kürzesten Pfad wie A\*, besucht aber bis zu $95\,\%$ weniger Knoten und benötigt dramatisch weniger Heap-Operationen.

---

## 6. Contraction Hierarchies (CH - Geisberger, Sanders, Schultes, Delling 2008)

### Paradigmenwechsel: Vorberechnung & Beschleunigung
Auf großen Straßengraphen (z. B. ganz Europa mit $\approx 50$ Millionen Knoten) benötigt Dijkstra mehrere Sekunden.
Contraction Hierarchies erreicht Beschleunigungsfaktoren von **$1.000\times$ bis $10.000\times$** (Sub-Millisekunden-Antwortzeiten) durch eine zweiphasige Methode:
1. **Preprocessing (Kontraktionsphase):** Berechnet hierarchische Abkürzungen (Shortcuts) offline.
2. **Query (Suchphase):** Extrem schnelle bidirektionale Suche auf zwei gerichteten azyklischen Teilgraphen.

### Phase 1: Knotenkontraktion
Knoten $v \in V$ werden nach einer Heuristik geordnet und einer nach dem anderen aus dem Graphen "entfernt" (kontrahiert):

Beim Entfernen von $v$ muss sichergestellt werden, dass alle kürzesten Pfade zwischen den verbleibenden Nachbarn intakt bleiben.
Seien $u \in N_{in}(v)$ ein Vorgänger und $w \in N_{out}(v)$ ein Nachfolger:
- Pfadlänge über $v$: $L = w(u, v) + w(v, w)$.
- **Witness Search:** Eine lokale Dijkstra-Suche prüft im Restgraphen $G \setminus \{v\}$, ob ein alternativer Pfad $P_{\text{alt}}$ von $u$ nach $w$ existiert mit:
$$c(P_{\text{alt}}) \le w(u, v) + w(v, w)$$
- Falls **kein** solcher Pfad existiert ($c(P_{\text{alt}}) > L$), ist der Pfad über $v$ der eindeutig kürzeste. Es muss eine Abkürzungskante (Shortcut) $(u, w)$ mit Gewicht $w(u, w) = L$ eingefügt werden.

#### Knotenordnung (Node Ordering)
Die Reihenfolge der Kontraktion bestimmt die Dichte der Abkürzungen. Wir verwenden eine dynamische Prioritätswarteschlange mit der Kostenfunktion:
$$\text{Priority}(v) = \text{EdgeDifference}(v) + \text{ContractedNeighbors}(v)$$
wobei:
- $\text{EdgeDifference}(v) = |S_v| - \text{deg}_{in}(v) - \text{deg}_{out}(v)$ (Netto-Veränderung der Kantenanzahl).
- $\text{ContractedNeighbors}(v)$ die räumliche Gleichverteilung der Kontraktion erzwingt.

Jedem Knoten $v$ wird nach Kontraktion sein Rang zugewiesen:
$$\text{rank}(v) \in \{1, 2, \dots, |V|\}$$

### Phase 2: CH-Query (Bidirektionale Aufwärtssuche)
Mit den berechneten Rängen definieren wir den Aufwärtsgraphen $G^\uparrow$ und den Abwärtsgraphen $G^\downarrow$:
$$E^\uparrow = \{(u, v) \in E \cup S \mid \text{rank}(u) < \text{rank}(v)\}$$
$$E^\downarrow = \{(u, v) \in E \cup S \mid \text{rank}(u) > \text{rank}(v)\}$$

Zur Beantwortung einer Anfrage $(s, t)$:
1. Eine Vorwärtssuche startet bei $s$ und relaxiert **ausschließlich Kanten in $E^\uparrow$** (stets aufsteigend im Rang).
2. Eine Rückwärtssuche startet bei $t$ und relaxiert rückwärts gerichtete Kanten (aufsteigend im Rang).
3. Beide Suchen treffen sich an einem gemeinsamen Knoten $m \in V$, der den Scheitelpunkt des kürzesten Pfades darstellt:
$$\mu(s, t) = \min_{v \in \text{Settled}^\uparrow \cap \text{Settled}^\downarrow} \left(d^\uparrow[v] + d^\downarrow[v]\right)$$

Da beide Suchen strikt hierarchisch "nach oben" laufen, werden pro Anfrage typischerweise nur wenige hundert bis tausend Kanten evaluiert – unabhängig von der Gesamtgröße des Kontinents!

### Rekursives Pfad-Unpacking
Eine Abkürzungskante $e = (u, w)$ speichert ihren mittleren Kontraktionsknoten $v_{\text{mid}}$.
Zur Rekonstruktion des vollständigen Pfades wird $e$ rekursiv entpackt:
$$\text{unpack}(u, w) = \langle \text{unpack}(u, v_{\text{mid}}), \; v_{\text{mid}}, \; \text{unpack}(v_{\text{mid}}, w) \rangle$$
Basisfall: Ist $(u, w)$ eine ursprüngliche Kante aus $E$, wird sie direkt übernommen.

---

## 7. Bidirektionaler Dijkstra-Algorithmus

### Mathematisches Prinzip & Duale Suchfronten
Während der klassische unidirektionale Dijkstra-Algorithmus einen Suchkreis mit Radius $R = \mu(s, t)$ und einer Suchfläche von $\approx \pi R^2$ aufspannt, führt der **Bidirektionale Dijkstra** zeitgleich zwei unabhängige Suchen durch:
1. Eine **Vorwärtssuche (Forward Search)** ausgehend von Startknoten $s$ im Originalgraphen $G = (V, E, w)$ mit Distanzvektor $d_f$ und Min-Heap $Q_f$.
2. Eine **Rückwärtssuche (Backward Search)** ausgehend von Zielknoten $t$ im transponierten Graphen $G^{\text{rev}} = (V, E^{\text{rev}}, w)$ (also entlang eingehender Kanten) mit Distanzvektor $d_b$ und Min-Heap $Q_b$.

Treffen sich beide Suchkreise etwa auf halber Strecke bei Radius $r = \frac{R}{2}$, so beträgt die durchsuchte Fläche:
$$A_{\text{bidi}} \approx \pi \left(\frac{R}{2}\right)^2 + \pi \left(\frac{R}{2}\right)^2 = 2 \cdot \frac{\pi R^2}{4} = \frac{1}{2} \pi R^2$$
Der theoretische Suchraum halbiert sich somit im zweidimensionalen Raum im Vergleich zur unidirektionalen Suche.

### Relaxationsschritte & Treffpunkt-Aktualisierung
Die beiden Suchen wechseln sich abwechselnd schrittweise ab (z. B. immer der Heap mit dem kleineren Minimalwert an der Spitze):
- Wird in der Vorwärtssuche eine Kante $(u, v) \in E$ relaxiert und wurde $v$ bereits von der Rückwärtssuche besucht ($d_b[v] < \infty$), so bildet der Pfad über $v$ einen Kandidaten mit Gesamtlänge:
  $$L = d_f[u] + w(u, v) + d_b[v]$$
- Wir pflegen kontinuierlich die beste bisher gefundene Pfadlänge:
  $$\mu = \min(\mu, \; d_f[u] + w(u, v) + d_b[v])$$
  und merken uns den verbindenden Knoten $m = v$.

### Korrekte Abbruchbedingung & Optimalitätsbeweis
Ein weit verbreiteter Trugschluss besteht in der Annahme, dass der erste Knoten, der von *beiden* Suchen berührt wird, zwingend auf dem kürzesten Pfad liegt. Dies ist bei Kantengewichten mit unterschiedlicher Länge **falsch**.

*Theorem (Strikte Abbruchbedingung):*
Seien $top(Q_f)$ der minimale Distanzwert in $Q_f$ und $top(Q_b)$ der minimale Distanzwert in $Q_b$.
Die bidirektionale Suche darf terminieren, sobald gilt:
$$top(Q_f) + top(Q_b) \ge \mu$$
Zu diesem Zeitpunkt ist der über $\mu$ gespeicherte Pfad nachweislich der globale kürzeste Pfad.

*Beweis:*
Angenommen, es existiert ein noch unentdeckter Pfad $P^*$ von $s$ nach $t$ mit Kosten $c(P^*) < \mu$. Da $P^*$ von $s$ nach $t$ verläuft, muss er mindestens einen Knoten $x$ enthalten, der sich zum Abbruchzeitpunkt in $Q_f$ oder noch davor befindet, sowie einen Knoten $y$, der sich in $Q_b$ befindet. Folglich gilt:
$$c(P^*) \ge d_f[x] + d_b[y] \ge top(Q_f) + top(Q_b) \ge \mu$$
Dies steht im Widerspruch zu $c(P^*) < \mu$. Daher ist der Pfad mit Länge $\mu$ optimal. $\square$

---

## 8. Bidirektionaler A\*-Algorithmus

### Das Konsistenzproblem bei Heuristiken
Im Gegensatz zu Dijkstra reicht es bei A\* **nicht** aus, einfach eine Vorwärtsheuristik $h_f(v) = d(v, t)$ und eine Rückwärtsheuristik $h_b(v) = d(s, v)$ zu verwenden. Da $h_f$ und $h_b$ in entgegengesetzte Richtungen orientiert sind, ist die Summe der reduzierten Kantengewichte nicht mehr symmetrisch, und die Standardabbruchbedingung garantiert **keine** Optimalität mehr.

### Lösung: Symmetrische Potentialfunktion (Ikeda et al. 1994)
Um nachweisbare Optimalität zu garantieren, transformieren wir den Graphen mittels einer gemeinsamen **Potentialfunktion** $p: V \to \mathbb{R}$.
Definiere für jeden Knoten $v \in V$:
$$p(v) = \frac{1}{2} \left( h_f(v) - h_b(v) \right)$$
wobei $h_f(v) = d_{\text{hav}}(v, t)$ die Luftlinie zum Ziel und $h_b(v) = d_{\text{hav}}(s, v)$ die Luftlinie zum Start ist.

Die reduzierten Kantengewichte lauten für die Vorwärtssuche:
$$w_p(u, v) = w(u, v) - p(u) + p(v) = w(u, v) - \frac{1}{2}(h_f(u) - h_b(u)) + \frac{1}{2}(h_f(v) - h_b(v))$$
und für die Rückwärtssuche:
$$w_p^{\text{rev}}(v, u) = w(u, v) - p(v) + p(u) = w(u, v) + p(u) - p(v)$$

Da $h_f$ und $h_b$ metrische Dreiecksungleichungen erfüllen ($h_f(u) - h_f(v) \le w(u, v)$ und $h_b(v) - h_b(u) \le w(u, v)$), gilt streng:
$$w_p(u, v) \ge 0 \quad \text{und} \quad w_p^{\text{rev}}(v, u) \ge 0$$
Alle reduzierten Kantengewichte bleiben nicht-negativ.

### Abbruchbedingung von Bidirektionalem A\*
Die Prioritäten in den Heaps lauten:
$$f_f(v) = g_f(v) + p(v) - p(s)$$
$$f_b(v) = g_b(v) - p(v) + p(t)$$

Die Suche bricht ab, sobald:
$$\min_{u \in Q_f} f_f(u) + \min_{v \in Q_b} f_b(v) \ge \mu + p(t) - p(s)$$
Der beste Pfad mit realen Kosten $\mu = g_f(m) + g_b(m)$ über den gemeinsamen Treffpunkt $m$ ist garantiert exakt optimal.

---

## 9. Reale Geschwindigkeitsbegrenzungen & Routing-Metriken

### Modellierung von Fahrzeit vs. Distanz
Auf realen Straßennetzen ist der kürzeste Weg in Metern selten der schnellste Weg. Ein Navigationssystem muss zwischen zwei fundamentalen Metriken unterscheiden:

#### 1. Distanz-Metrik (Kürzeste Strecke)
$$w_{\text{dist}}(e) = \text{length}(e) \quad [\text{in Metern}]$$
Kantengewichte entsprechen exakt der geometrischen Bogenlänge auf der Erdoberfläche.

#### 2. Fahrzeit-Metrik (Schnellste Route)
$$w_{\text{time}}(e) = \frac{\text{length}(e)}{v_{\max}(e)} \quad [\text{in Sekunden}]$$
wobei $v_{\max}(e)$ die zulässige bzw. realistische Höchstgeschwindigkeit des Straßenabschnitts ist (umgerechnet in $\text{m/s}$).

### OpenStreetMap Straßenklassifizierung in Leer (Ostfriesland)
Für die Stadt Leer und das Umland (A31, A28, B70, Innenstadtring, Wohngebiete) gilt folgende Zuordnungstabelle:

| OSM Highway-Tag | Geschwindigkeitslimit $v_{\max}$ | $v_{\max}$ in $\text{m/s}$ | Funktion im Verkehrsnetz |
| :--- | :--- | :--- | :--- |
| `motorway` | $120\,\text{km/h}$ | $33{,}33\,\text{m/s}$ | Autobahn (z. B. A31 Emsland-Autobahn, A28 nach Oldenburg) |
| `motorway_link` | $60\,\text{km/h}$ | $16{,}67\,\text{m/s}$ | Autobahnauf- und -abfahrten |
| `trunk` | $100\,\text{km/h}$ | $27{,}78\,\text{m/s}$ | Kraftfahrstraße / autobahnähnliche Bundesstraße (z. B. B70) |
| `trunk_link` | $50\,\text{km/h}$ | $13{,}89\,\text{m/s}$ | Zubringer zu Kraftfahrstraßen |
| `primary` | $70\,\text{km/h}$ | $19{,}44\,\text{m/s}$ | Hauptverkehrsstraßen, überörtliche Verbindungsstraßen |
| `primary_link` | $40\,\text{km/h}$ | $11{,}11\,\text{m/s}$ | Abzweigungen von Hauptverkehrsstraßen |
| `secondary` | $60\,\text{km/h}$ | $16{,}67\,\text{m/s}$ | Wichtige Verbindungsstraßen (z. B. Bremer Straße, Heisfelder Straße) |
| `tertiary` | $50\,\text{km/h}$ | $13{,}89\,\text{m/s}$ | Zubringerstraßen innerorts, Stadtring |
| `unclassified` | $50\,\text{km/h}$ | $13{,}89\,\text{m/s}$ | Verbindungsstraßen ohne Vorfahrtsrang |
| `residential` | $30\,\text{km/h}$ | $8{,}33\,\text{m/s}$ | Reine Wohnstraßen, Tempo-30-Zonen |
| `living_street` | $10\,\text{km/h}$ | $2{,}78\,\text{m/s}$ | Spielstraßen / Verkehrsberuhigte Bereiche (Schrittgeschwindigkeit) |

### Auswirkung auf den Pfadverlauf (Phänomenologischer Vergleich)
- **Distanz-Routing:** Der Algorithmus nimmt kleinste Nebenstraßen, Wohngebiete und Spielstraßen in Kauf, wenn dies wenige Meter spart.
- **Zeit-Routing:** Der Algorithmus leitet den Verkehr bevorzugt auf übergeordnete Straßen (z. B. Stadtring, B70, Autobahn), da eine $120\,\text{km/h}$-Autobahn pro Sekunde $33{,}33\,\text{m}$ überbrückt, während eine $30\,\text{km/h}$-Wohnstraße nur $8{,}33\,\text{m}$ schafft. Selbst ein Umweg von $2\,\text{km}$ über den Ring ist oft minutenweise schneller als die Abkürzung durch verwinkelte Tempo-30-Wohnzonen.
- **Heuristische Zulässigkeit bei Fahrzeit:** Für die Heuristik $h_{\text{time}}(v)$ muss als Maximalgeschwindigkeit die globale Obergrenze des gesamten Netzes ($v_{\text{global\_max}} = 120\,\text{km/h} = 33{,}33\,\text{m/s}$) eingesetzt werden:
  $$h_{\text{time}}(v) = \frac{d_{\text{hav}}(v, t)}{v_{\text{global\_max}}}$$
  Da kein Fahrzeug schneller als $120\,\text{km/h}$ fahren kann, wird die verbleibende Reisezeit niemals überschätzt ($h \le h^*$), wodurch A\* die strikte Optimalität garantiert.

