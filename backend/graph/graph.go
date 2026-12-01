package graph

import (
	"math"
	"math/rand"
	"sync"
)

// NodeID represents a unique node identifier.
type NodeID uint32

// NoNode represents an unassigned or sentinel node ID.
const NoNode = NodeID(math.MaxUint32)

// Node represents a geographic point or road intersection.
type Node struct {
	ID   NodeID  `json:"id"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
	Name string  `json:"name,omitempty"`
}

// Edge represents a directed road connection.
type Edge struct {
	From        NodeID  `json:"from"`
	To          NodeID  `json:"to"`
	Weight      float64 `json:"weight"`        // Active routing cost (travel time in seconds or distance in meters)
	Distance    float64 `json:"distance"`      // Physical length in meters
	TravelTimeS float64 `json:"travel_time_s"` // Physical travel time in seconds: distance / (speed / 3.6)
	Speed       float64 `json:"speed"`         // Speed limit in km/h
	OneWay      bool    `json:"oneway"`        // true if one-way
	RoadType    string  `json:"road_type,omitempty"`
	Name        string  `json:"name,omitempty"`
}

// Graph holds the road network with adjacency lists for fast forward & backward traversal.
type Graph struct {
	mu          sync.RWMutex
	Nodes       []Node
	OutEdges    [][]Edge
	InEdges     [][]Edge
	CostMetric  string  `json:"cost_metric"`   // "time" (Schnellste Route) or "distance" (Kürzeste Route)
	MaxSpeedKmh float64 `json:"max_speed_kmh"` // Maximum road speed in the network (e.g. 120 km/h)

	MinLat float64 `json:"min_lat"`
	MaxLat float64 `json:"max_lat"`
	MinLon float64 `json:"min_lon"`
	MaxLon float64 `json:"max_lon"`

	// Spatial grid hash for fast nearest neighbor lookup
	cellSize float64
	grid     map[int64][]NodeID
}

// EarthRadius in meters
const EarthRadius = 6371000.0

// Haversine calculates great-circle distance between two geocoordinates in meters.
func Haversine(lat1, lon1, lat2, lon2 float64) float64 {
	dLat := (lat2 - lat1) * (math.Pi / 180.0)
	dLon := (lon2 - lon1) * (math.Pi / 180.0)

	rLat1 := lat1 * (math.Pi / 180.0)
	rLat2 := lat2 * (math.Pi / 180.0)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rLat1)*math.Cos(rLat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return EarthRadius * c
}

// NewGraph initializes an empty graph.
func NewGraph() *Graph {
	return &Graph{
		Nodes:       make([]Node, 0),
		OutEdges:    make([][]Edge, 0),
		InEdges:     make([][]Edge, 0),
		CostMetric:  "time", // default: fastest route with speed limits factored in!
		MaxSpeedKmh: 120.0,
		MinLat:      90.0,
		MaxLat:      -90.0,
		MinLon:      180.0,
		MaxLon:      -180.0,
		cellSize:    0.005, // approx 500m
		grid:        make(map[int64][]NodeID),
	}
}

// SetCostMetric switches active edge weights between "time" (travel time in seconds, default) and "distance" (meters).
func (g *Graph) SetCostMetric(metric string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.CostMetric = metric
	for u := range g.OutEdges {
		for i := range g.OutEdges[u] {
			if metric == "distance" {
				g.OutEdges[u][i].Weight = g.OutEdges[u][i].Distance
			} else {
				g.OutEdges[u][i].Weight = g.OutEdges[u][i].TravelTimeS
			}
		}
	}
	for u := range g.InEdges {
		for i := range g.InEdges[u] {
			if metric == "distance" {
				g.InEdges[u][i].Weight = g.InEdges[u][i].Distance
			} else {
				g.InEdges[u][i].Weight = g.InEdges[u][i].TravelTimeS
			}
		}
	}
}

// ComputePathMetrics calculates total distance, total travel time, average speed, and street names along a path.
func (g *Graph) ComputePathMetrics(path []NodeID) (float64, float64, float64, []string) {
	if len(path) <= 1 {
		return 0, 0, 0, nil
	}
	totalDist := 0.0
	totalTime := 0.0
	var streets []string
	seenStreet := make(map[string]bool)

	for i := 0; i < len(path)-1; i++ {
		u := path[i]
		v := path[i+1]
		var matchedEdge *Edge
		for j := range g.OutEdges[u] {
			if g.OutEdges[u][j].To == v {
				matchedEdge = &g.OutEdges[u][j]
				break
			}
		}
		if matchedEdge != nil {
			totalDist += matchedEdge.Distance
			totalTime += matchedEdge.TravelTimeS
			if matchedEdge.Name != "" && !seenStreet[matchedEdge.Name] {
				seenStreet[matchedEdge.Name] = true
				streets = append(streets, matchedEdge.Name)
			}
		} else {
			uNode := g.Nodes[u]
			vNode := g.Nodes[v]
			d := Haversine(uNode.Lat, uNode.Lon, vNode.Lat, vNode.Lon)
			totalDist += d
			totalTime += d / (50.0 / 3.6)
		}
	}
	avgSpeed := 0.0
	if totalTime > 0 {
		avgSpeed = (totalDist / totalTime) * 3.6
	}
	return totalDist, totalTime, avgSpeed, streets
}

// AddNode adds a vertex to the graph.
func (g *Graph) AddNode(lat, lon float64, name string) NodeID {
	g.mu.Lock()
	defer g.mu.Unlock()

	id := NodeID(len(g.Nodes))
	node := Node{
		ID:   id,
		Lat:  lat,
		Lon:  lon,
		Name: name,
	}
	g.Nodes = append(g.Nodes, node)
	g.OutEdges = append(g.OutEdges, make([]Edge, 0))
	g.InEdges = append(g.InEdges, make([]Edge, 0))

	if lat < g.MinLat {
		g.MinLat = lat
	}
	if lat > g.MaxLat {
		g.MaxLat = lat
	}
	if lon < g.MinLon {
		g.MinLon = lon
	}
	if lon > g.MaxLon {
		g.MaxLon = lon
	}

	// Insert into spatial grid
	cellKey := g.gridKey(lat, lon)
	g.grid[cellKey] = append(g.grid[cellKey], id)

	return id
}

// AddEdge adds a directed edge between two existing nodes.
func (g *Graph) AddEdge(from, to NodeID, speed float64, roadType string, oneway bool) {
	if int(from) >= len(g.Nodes) || int(to) >= len(g.Nodes) {
		return
	}
	u := g.Nodes[from]
	v := g.Nodes[to]
	dist := Haversine(u.Lat, u.Lon, v.Lat, v.Lon)
	if speed <= 0 {
		speed = 50.0 // default 50 km/h
	}
	if speed > g.MaxSpeedKmh {
		g.MaxSpeedKmh = speed
	}
	speedMs := speed / 3.6
	travelTimeS := dist / speedMs

	weight := travelTimeS
	if g.CostMetric == "distance" {
		weight = dist
	}

	eForward := Edge{
		From:        from,
		To:          to,
		Weight:      weight,
		Distance:    dist,
		TravelTimeS: travelTimeS,
		Speed:       speed,
		OneWay:      oneway,
		RoadType:    roadType,
	}

	g.OutEdges[from] = append(g.OutEdges[from], eForward)
	g.InEdges[to] = append(g.InEdges[to], eForward)

	if !oneway {
		eBackward := Edge{
			From:        to,
			To:          from,
			Weight:      weight,
			Distance:    dist,
			TravelTimeS: travelTimeS,
			Speed:       speed,
			OneWay:      oneway,
			RoadType:    roadType,
		}
		g.OutEdges[to] = append(g.OutEdges[to], eBackward)
		g.InEdges[from] = append(g.InEdges[from], eBackward)
	}
}

func (g *Graph) gridKey(lat, lon float64) int64 {
	cx := int64(math.Floor(lat / g.cellSize))
	cy := int64(math.Floor(lon / g.cellSize))
	return (cx << 32) ^ (cy & 0xFFFFFFFF)
}

// FindNearestNode finds the closest graph node to given coordinates.
func (g *Graph) FindNearestNode(lat, lon float64) (NodeID, float64) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if len(g.Nodes) == 0 {
		return 0, math.Inf(1)
	}

	bestID := NodeID(0)
	bestDist := math.Inf(1)

	// Search neighboring grid cells
	cx := int64(math.Floor(lat / g.cellSize))
	cy := int64(math.Floor(lon / g.cellSize))

	searchedAny := false
	for dx := int64(-2); dx <= 2; dx++ {
		for dy := int64(-2); dy <= 2; dy++ {
			key := ((cx + dx) << 32) ^ ((cy + dy) & 0xFFFFFFFF)
			if ids, ok := g.grid[key]; ok {
				searchedAny = true
				for _, id := range ids {
					n := g.Nodes[id]
					d := Haversine(lat, lon, n.Lat, n.Lon)
					if d < bestDist {
						bestDist = d
						bestID = id
					}
				}
			}
		}
	}

	// Fallback to full search if outside localized grid radius
	if !searchedAny || bestDist > 5000 {
		for _, n := range g.Nodes {
			d := Haversine(lat, lon, n.Lat, n.Lon)
			if d < bestDist {
				bestDist = d
				bestID = n.ID
			}
		}
	}

	return bestID, bestDist
}

// NodeCount returns total number of nodes.
func (g *Graph) NodeCount() int {
	return len(g.Nodes)
}

// EdgeCount returns total number of directed edges.
func (g *Graph) EdgeCount() int {
	total := 0
	for _, edges := range g.OutEdges {
		total += len(edges)
	}
	return total
}

// CreateRealisticCityNetwork generates a rich, realistic road network of an urban center
// (e.g. Frankfurt / Berlin center with radial highways, ring roads, arterials, and dense residential grids).
func CreateRealisticCityNetwork(centerLat, centerLon float64, radiusKm float64, nodeDensity int) *Graph {
	g := NewGraph()
	rng := rand.New(rand.NewSource(42)) // Deterministic seed for reproducible benchmarks

	// We create a realistic layout:
	// 1. Center ring road (Innenstadt-Ring)
	// 2. Outer expressway beltway (Autobahnring)
	// 3. Radial avenues connecting center to outer beltway
	// 4. Dense street grid in inner districts
	// 5. Suburban organic road patterns

	kmToLat := 1.0 / 111.32
	kmToLon := 1.0 / (111.32 * math.Cos(centerLat*math.Pi/180.0))

	// Central hub node
	centerNode := g.AddNode(centerLat, centerLon, "Stadtzentrum Hauptplatz")

	// Ring 1 (Inner ring)
	r1Km := radiusKm * 0.25
	numR1 := 12
	r1Nodes := make([]NodeID, numR1)
	for i := 0; i < numR1; i++ {
		angle := float64(i) * 2 * math.Pi / float64(numR1)
		lat := centerLat + r1Km*math.Sin(angle)*kmToLat + (rng.Float64()-0.5)*0.002
		lon := centerLon + r1Km*math.Cos(angle)*kmToLon + (rng.Float64()-0.5)*0.002
		r1Nodes[i] = g.AddNode(lat, lon, "Innenstadtring Kreuzung")
	}
	for i := 0; i < numR1; i++ {
		next := (i + 1) % numR1
		g.AddEdge(r1Nodes[i], r1Nodes[next], 50, "primary", false)
		g.AddEdge(centerNode, r1Nodes[i], 40, "secondary", false)
	}

	// Ring 2 (Middle ring / Tangente)
	r2Km := radiusKm * 0.55
	numR2 := 24
	r2Nodes := make([]NodeID, numR2)
	for i := 0; i < numR2; i++ {
		angle := float64(i) * 2 * math.Pi / float64(numR2)
		lat := centerLat + r2Km*math.Sin(angle)*kmToLat + (rng.Float64()-0.5)*0.003
		lon := centerLon + r2Km*math.Cos(angle)*kmToLon + (rng.Float64()-0.5)*0.003
		r2Nodes[i] = g.AddNode(lat, lon, "Mittelring Kreuzung")
	}
	for i := 0; i < numR2; i++ {
		next := (i + 1) % numR2
		g.AddEdge(r2Nodes[i], r2Nodes[next], 60, "primary", false)
		// Connect to closest inner ring node
		closestR1 := r1Nodes[i%numR1]
		g.AddEdge(closestR1, r2Nodes[i], 50, "primary", false)
	}

	// Ring 3 (Outer Autobahn Ring / Schnellstraße)
	r3Km := radiusKm * 0.95
	numR3 := 36
	r3Nodes := make([]NodeID, numR3)
	for i := 0; i < numR3; i++ {
		angle := float64(i) * 2 * math.Pi / float64(numR3)
		lat := centerLat + r3Km*math.Sin(angle)*kmToLat
		lon := centerLon + r3Km*math.Cos(angle)*kmToLon
		r3Nodes[i] = g.AddNode(lat, lon, "Autobahnkreuz / Anschlussstelle")
	}
	for i := 0; i < numR3; i++ {
		next := (i + 1) % numR3
		g.AddEdge(r3Nodes[i], r3Nodes[next], 120, "motorway", true)
		g.AddEdge(r3Nodes[next], r3Nodes[i], 120, "motorway", true)
		if i%3 == 0 {
			closestR2 := r2Nodes[(i*numR2/numR3)%numR2]
			g.AddEdge(closestR2, r3Nodes[i], 80, "trunk", false)
		}
	}

	// Generate Urban Grid Sectors
	gridRows := int(math.Sqrt(float64(nodeDensity)))
	gridCols := gridRows
	dLatStep := (radiusKm * 1.6 * kmToLat) / float64(gridRows)
	dLonStep := (radiusKm * 1.6 * kmToLon) / float64(gridCols)
	startLat := centerLat - (radiusKm * 0.8 * kmToLat)
	startLon := centerLon - (radiusKm * 0.8 * kmToLon)

	gridMatrix := make([][]NodeID, gridRows)
	for r := 0; r < gridRows; r++ {
		gridMatrix[r] = make([]NodeID, gridCols)
		for c := 0; c < gridCols; c++ {
			// Jitter slightly for natural road curve
			lat := startLat + float64(r)*dLatStep + (rng.Float64()-0.5)*dLatStep*0.3
			lon := startLon + float64(c)*dLonStep + (rng.Float64()-0.5)*dLonStep*0.3
			gridMatrix[r][c] = g.AddNode(lat, lon, "Wohngebiet / Seitenstraße")
		}
	}

	// Connect grid nodes orthogonally and diagonally where sensible
	for r := 0; r < gridRows; r++ {
		for c := 0; c < gridCols; c++ {
			curr := gridMatrix[r][c]
			// East
			if c+1 < gridCols {
				g.AddEdge(curr, gridMatrix[r][c+1], 30+rng.Float64()*20, "residential", false)
			}
			// South
			if r+1 < gridRows {
				g.AddEdge(curr, gridMatrix[r+1][c], 30+rng.Float64()*20, "residential", false)
			}
			// Occasional diagonal shortcut or one-way alley
			if r+1 < gridRows && c+1 < gridCols && rng.Float64() < 0.25 {
				g.AddEdge(curr, gridMatrix[r+1][c+1], 30, "service", rng.Float64() < 0.5)
			}
		}
	}

	// Interconnect grid with ring roads
	for _, rNode := range r1Nodes {
		n := g.Nodes[rNode]
		rIdx := int((n.Lat - startLat) / dLatStep)
		cIdx := int((n.Lon - startLon) / dLonStep)
		if rIdx >= 0 && rIdx < gridRows && cIdx >= 0 && cIdx < gridCols {
			g.AddEdge(rNode, gridMatrix[rIdx][cIdx], 40, "tertiary", false)
		}
	}

	for _, rNode := range r2Nodes {
		n := g.Nodes[rNode]
		rIdx := int((n.Lat - startLat) / dLatStep)
		cIdx := int((n.Lon - startLon) / dLonStep)
		if rIdx >= 0 && rIdx < gridRows && cIdx >= 0 && cIdx < gridCols {
			g.AddEdge(rNode, gridMatrix[rIdx][cIdx], 40, "tertiary", false)
		}
	}

	return g
}
