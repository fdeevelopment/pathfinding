package graph

import (
	"encoding/json"
	"fmt"
	"os"
)

type OSMNodeDTO struct {
	ID    NodeID  `json:"id"`
	OSMID int64   `json:"osm_id"`
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
}

type OSMEdgeDTO struct {
	From     NodeID  `json:"from"`
	To       NodeID  `json:"to"`
	Weight   float64 `json:"weight"`
	Speed    float64 `json:"speed"`
	RoadType string  `json:"road_type"`
	Name     string  `json:"name"`
	OneWay   bool    `json:"oneway"`
}

type OSMGraphDTO struct {
	City  string       `json:"city"`
	Nodes []OSMNodeDTO `json:"nodes"`
	Edges []OSMEdgeDTO `json:"edges"`
}

// LoadRealOSMGraph loads an extracted real-world OpenStreetMap graph.
func LoadRealOSMGraph(filePath string) (*Graph, error) {
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("could not read OSM graph file %s: %w", filePath, err)
	}

	var dto OSMGraphDTO
	if err := json.Unmarshal(fileData, &dto); err != nil {
		return nil, fmt.Errorf("could not unmarshal OSM graph JSON: %w", err)
	}

	// 1. Isolate the Largest Connected Component (LCC) to guarantee reachability between all nodes
	n := len(dto.Nodes)
	adj := make([][]NodeID, n)
	for _, e := range dto.Edges {
		if int(e.From) < n && int(e.To) < n {
			adj[e.From] = append(adj[e.From], e.To)
			adj[e.To] = append(adj[e.To], e.From)
		}
	}

	visited := make([]bool, n)
	var largestComp []NodeID
	for i := 0; i < n; i++ {
		if !visited[i] {
			var comp []NodeID
			q := []NodeID{NodeID(i)}
			visited[i] = true
			for len(q) > 0 {
				curr := q[len(q)-1]
				q = q[:len(q)-1]
				comp = append(comp, curr)
				for _, neighbor := range adj[curr] {
					if !visited[neighbor] {
						visited[neighbor] = true
						q = append(q, neighbor)
					}
				}
			}
			if len(comp) > len(largestComp) {
				largestComp = comp
			}
		}
	}

	oldToNew := make(map[NodeID]NodeID, len(largestComp))
	for newID, oldID := range largestComp {
		oldToNew[oldID] = NodeID(newID)
	}

	g := NewGraph()
	g.Nodes = make([]Node, len(largestComp))
	g.OutEdges = make([][]Edge, len(largestComp))
	g.InEdges = make([][]Edge, len(largestComp))

	for newID, oldID := range largestComp {
		nodeDTO := dto.Nodes[oldID]
		g.Nodes[newID] = Node{
			ID:   NodeID(newID),
			Lat:  nodeDTO.Lat,
			Lon:  nodeDTO.Lon,
			Name: fmt.Sprintf("OSM:%d", nodeDTO.OSMID),
		}

		if nodeDTO.Lat < g.MinLat {
			g.MinLat = nodeDTO.Lat
		}
		if nodeDTO.Lat > g.MaxLat {
			g.MaxLat = nodeDTO.Lat
		}
		if nodeDTO.Lon < g.MinLon {
			g.MinLon = nodeDTO.Lon
		}
		if nodeDTO.Lon > g.MaxLon {
			g.MaxLon = nodeDTO.Lon
		}

		// Insert into spatial grid
		cellKey := g.gridKey(nodeDTO.Lat, nodeDTO.Lon)
		g.grid[cellKey] = append(g.grid[cellKey], NodeID(newID))
	}

	for _, e := range dto.Edges {
		newFrom, okFrom := oldToNew[e.From]
		newTo, okTo := oldToNew[e.To]
		if !okFrom || !okTo {
			continue
		}

		dist := e.Weight // in meters
		speed := e.Speed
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

		edge := Edge{
			From:        newFrom,
			To:          newTo,
			Weight:      weight,
			Distance:    dist,
			TravelTimeS: travelTimeS,
			Speed:       speed,
			RoadType:    e.RoadType,
			OneWay:      e.OneWay,
			Name:        e.Name,
		}

		g.OutEdges[newFrom] = append(g.OutEdges[newFrom], edge)
		g.InEdges[newTo] = append(g.InEdges[newTo], edge)
	}

	return g, nil
}
