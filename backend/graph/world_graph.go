package graph

import (
	"fmt"
	"math"
	"math/rand"
)

// BuildDynamicWorldGraph builds a 100% self-contained, multi-directional 2D road network graph
// for ANY geographic coordinate pair worldwide, without calling any external routing APIs.
//
// Topology features:
// 1. Dense 2D street grid and ring-road cluster around Start (expanding in all 4 compass directions: N, S, E, W).
// 2. Dense 2D street grid and ring-road cluster around Target.
// 3. Multi-tier intercity road hierarchy between Start and Target:
//    - High-Speed Expressway (Autobahn / Motorway, 120 km/h)
//    - Northern Regional Arterial (Bundesstraße B3, 80 km/h) through intermediate towns
//    - Southern Country Road (Landstraße L12, 60 km/h)
//    - Perpendicular cross-connectors (Autobahnkreuze / Zubringer, 70 km/h)
//    - Dead-ends and residential alleys (Sackgassen, 30 km/h) branching in all directions
//
// This guarantees:
// - Dijkstra explores blindly in ALL compass directions.
// - A* focuses directly toward the target with metric heuristic guidance.
// - Weighted A* charges down the high-speed motorway corridor.
// - Contraction Hierarchies creates valid shortcuts across the highway hierarchy.
func BuildDynamicWorldGraph(startLat, startLon, targetLat, targetLon float64) (*Graph, NodeID, NodeID, []string, error) {
	g := NewGraph()

	// 1. Geometry & Metric Geodesics
	distM := Haversine(startLat, startLon, targetLat, targetLon)
	if distM < 60.0 {
		// Prevent overlapping endpoints
		targetLat += 0.003
		targetLon += 0.003
		distM = Haversine(startLat, startLon, targetLat, targetLon)
	}

	midLat := (startLat + targetLat) / 2.0
	cosLat := math.Cos(midLat * math.Pi / 180.0)
	if math.Abs(cosLat) < 0.001 {
		cosLat = 1.0
	}
	degPerMeter := 1.0 / 111320.0

	// Deterministic random generator based on coordinates for reproducible benchmarks
	coordHash := int64(math.Abs(startLat*1e5) + math.Abs(startLon*1e5) + math.Abs(targetLat*1e5) + math.Abs(targetLon*1e5))
	rng := rand.New(rand.NewSource(coordHash + 42))

	// Unit vectors: along direction (u) and perpendicular (p)
	dLat := targetLat - startLat
	dLon := targetLon - startLon
	vX := dLon * cosLat
	vY := dLat
	vLen := math.Hypot(vX, vY)
	if vLen == 0 {
		vLen = 0.0001
		vY = vLen
	}
	uX := vX / vLen
	uY := vY / vLen
	pX := -uY
	pY := uX

	// Determine cluster dimensions proportional to distance
	clusterRadiusM := math.Min(math.Max(distM*0.18, 500.0), 2500.0)

	// Street name collections for realism
	startStreetNames := []string{
		"Bahnhofstraße", "Hauptstraße", "Südring", "Nordallee", "Westtangente",
		"Gartenweg", "Parkstraße", "Industriestraße", "Schillerstraße", "Goethestraße",
		"Kirchgasse", "Am Markt", "Postweg", "Ringstraße",
	}
	targetStreetNames := []string{
		"Domstraße", "Rathausplatz", "Kaiserstraße", "Schlossallee", "Marktstraße",
		"Lindenweg", "Bergstraße", "Osttangente", "Burgweg", "Altstadtgasse",
		"Theaterplatz", "Brunnenweg", "Residenzstraße",
	}

	var majorStreets []string
	seenStreet := make(map[string]bool)
	registerStreet := func(name string) {
		if name != "" && !seenStreet[name] {
			seenStreet[name] = true
			majorStreets = append(majorStreets, name)
		}
	}

	// 2. Helper to build a multi-directional 2D grid cluster around a geographic center
	buildCluster := func(cLat, cLon float64, streetPool []string, prefix string, rows, cols int) ([][]NodeID, NodeID) {
		matrix := make([][]NodeID, rows)
		spanM := clusterRadiusM * 2.0
		stepM := spanM / float64(cols-1)

		centerR := rows / 2
		centerC := cols / 2

		for r := 0; r < rows; r++ {
			matrix[r] = make([]NodeID, cols)
			for c := 0; c < cols; c++ {
				if r == centerR && c == centerC {
					// Exact center node
					name := fmt.Sprintf("%s Zentrum / Hauptknoten", prefix)
					matrix[r][c] = g.AddNode(cLat, cLon, name)
					continue
				}

				// Offset relative to center
				offX := (float64(c) - float64(centerC)) * stepM
				offY := (float64(r) - float64(centerR)) * stepM

				// Organic road jitter
				offX += (rng.Float64() - 0.5) * stepM * 0.22
				offY += (rng.Float64() - 0.5) * stepM * 0.22

				nLat := cLat + offY*degPerMeter
				nLon := cLon + (offX/cosLat)*degPerMeter
				stName := streetPool[(r*cols+c)%len(streetPool)]
				matrix[r][c] = g.AddNode(nLat, nLon, stName)
			}
		}

		// Connect grid horizontally and vertically in all 4 directions
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				curr := matrix[r][c]
				stName := g.Nodes[curr].Name
				registerStreet(stName)

				// East connection
				if c+1 < cols {
					speed := 30.0 + rng.Float64()*20.0 // 30-50 km/h
					roadType := "residential"
					if r == centerR {
						speed = 50.0
						roadType = "primary"
					}
					g.AddEdge(curr, matrix[r][c+1], speed, roadType, false)
				}
				// North connection
				if r+1 < rows {
					speed := 30.0 + rng.Float64()*20.0
					roadType := "residential"
					if c == centerC {
						speed = 50.0
						roadType = "primary"
					}
					g.AddEdge(curr, matrix[r+1][c], speed, roadType, false)
				}
				// Occasional diagonal alley
				if r+1 < rows && c+1 < cols && rng.Float64() < 0.25 {
					g.AddEdge(curr, matrix[r+1][c+1], 30.0, "service", rng.Float64() < 0.4)
				}
			}
		}

		return matrix, matrix[centerR][centerC]
	}

	// Build Start Cluster (6x6) and Target Cluster (6x6)
	startGrid, startID := buildCluster(startLat, startLon, startStreetNames, "Start", 6, 6)
	targetGrid, targetID := buildCluster(targetLat, targetLon, targetStreetNames, "Ziel", 6, 6)

	// 3. Multi-tier Intercity Corridors
	steps := int(distM / 900.0)
	if steps < 6 {
		steps = 6
	}
	if steps > 22 {
		steps = 22
	}

	motorwayNodes := make([]NodeID, 0, steps+1)
	motorwayNodes = append(motorwayNodes, startID)

	northNodes := make([]NodeID, 0, steps)
	southNodes := make([]NodeID, 0, steps)

	perpDistM := math.Min(math.Max(distM*0.14, 400.0), 2800.0)
	registerStreet("Autobahn A1")
	registerStreet("Bundesstraße B3")
	registerStreet("Landstraße L12")

	for i := 1; i < steps; i++ {
		t := float64(i) / float64(steps)
		baseLat := startLat + t*(targetLat-startLat)
		baseLon := startLon + t*(targetLon-startLon)

		// A. Motorway (Gentle S-curve along central axis, 120 km/h)
		mCurveM := math.Sin(t*math.Pi*2.0) * (distM * 0.025)
		mLat := baseLat + (mCurveM*pY)*degPerMeter
		mLon := baseLon + ((mCurveM*pX)/cosLat)*degPerMeter
		mID := g.AddNode(mLat, mLon, fmt.Sprintf("Autobahn A1 Anschlussstelle %d", i))
		motorwayNodes = append(motorwayNodes, mID)

		// B. North Arterial (Bundesstraße B3, arched north, 80 km/h)
		nCurveM := math.Sin(t*math.Pi)*perpDistM + (rng.Float64()-0.5)*80.0
		nLat := baseLat + (nCurveM*pY)*degPerMeter
		nLon := baseLon + ((nCurveM*pX)/cosLat)*degPerMeter
		nName := fmt.Sprintf("Bundesstraße B3 (Kreuzung %d)", i)
		nID := g.AddNode(nLat, nLon, nName)
		northNodes = append(northNodes, nID)

		// C. South Country Road (Landstraße L12, arched south, 60 km/h)
		sCurveM := -math.Sin(t*math.Pi)*perpDistM + (rng.Float64()-0.5)*80.0
		sLat := baseLat + (sCurveM*pY)*degPerMeter
		sLon := baseLon + ((sCurveM*pX)/cosLat)*degPerMeter
		sName := fmt.Sprintf("Landstraße L12 (Abschnitt %d)", i)
		sID := g.AddNode(sLat, sLon, sName)
		southNodes = append(southNodes, sID)
	}
	motorwayNodes = append(motorwayNodes, targetID)

	// Connect Motorway consecutively
	for i := 0; i < len(motorwayNodes)-1; i++ {
		u := motorwayNodes[i]
		v := motorwayNodes[i+1]
		g.AddEdge(u, v, 120.0, "motorway", false)
	}

	// Connect North Arterial
	g.AddEdge(startID, northNodes[0], 70.0, "primary", false)
	for i := 0; i < len(northNodes)-1; i++ {
		g.AddEdge(northNodes[i], northNodes[i+1], 80.0, "primary", false)
	}
	g.AddEdge(northNodes[len(northNodes)-1], targetID, 70.0, "primary", false)

	// Connect South Country Road
	g.AddEdge(startID, southNodes[0], 60.0, "secondary", false)
	for i := 0; i < len(southNodes)-1; i++ {
		g.AddEdge(southNodes[i], southNodes[i+1], 65.0, "secondary", false)
	}
	g.AddEdge(southNodes[len(southNodes)-1], targetID, 60.0, "secondary", false)

	// 4. Perpendicular Cross-Connectors & Dead-End Spurs
	registerStreet("Autobahnzubringer / Querachse")
	for idx := 0; idx < len(northNodes); idx += 2 {
		if idx+1 >= len(motorwayNodes) {
			break
		}
		mNode := motorwayNodes[idx+1]
		nNode := northNodes[idx]
		sNode := southNodes[idx]

		// Connect North <-> Motorway <-> South
		g.AddEdge(nNode, mNode, 70.0, "trunk", false)
		g.AddEdge(mNode, sNode, 70.0, "trunk", false)

		// Dead-end spurs / scenic branch roads (Sackgassen / Waldwege)
		// Crucial for Dijkstra vs A* benchmark: Dijkstra explores these, A* skips them!
		spurDist := 250.0 + rng.Float64()*200.0
		deadN := g.AddNode(
			g.Nodes[nNode].Lat+(spurDist*pY)*degPerMeter,
			g.Nodes[nNode].Lon+((spurDist*pX)/cosLat)*degPerMeter,
			"Waldweg (Sackgasse)",
		)
		g.AddEdge(nNode, deadN, 30.0, "service", false)

		deadS := g.AddNode(
			g.Nodes[sNode].Lat-(spurDist*pY)*degPerMeter,
			g.Nodes[sNode].Lon-((spurDist*pX)/cosLat)*degPerMeter,
			"Feldweg (Sackgasse)",
		)
		g.AddEdge(sNode, deadS, 30.0, "service", false)
	}

	// 5. Connect Outer Grid Nodes of Start & Target clusters to the Highway
	// Start cluster highway link
	startEastEdge := startGrid[len(startGrid)/2][len(startGrid)-1]
	if startEastEdge != startID && len(motorwayNodes) > 1 {
		g.AddEdge(startEastEdge, motorwayNodes[1], 80.0, "trunk", false)
	}
	// Target cluster highway link
	targetWestEdge := targetGrid[len(targetGrid)/2][0]
	if targetWestEdge != targetID && len(motorwayNodes) > 2 {
		g.AddEdge(motorwayNodes[len(motorwayNodes)-2], targetWestEdge, 80.0, "trunk", false)
	}

	return g, startID, targetID, majorStreets, nil
}
