package server

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"strconv"
	"time"

	"pathfinding-backend/algorithms"
	"pathfinding-backend/benchmark"
	"pathfinding-backend/graph"
)

type Server struct {
	Graph       *graph.Graph
	Grid        *graph.GridGraph
	CH          *algorithms.ContractionHierarchies
	Benchmarker *benchmark.Benchmarker
}

func NewServer(g *graph.Graph, grid *graph.GridGraph, ch *algorithms.ContractionHierarchies) *Server {
	return &Server{
		Graph:       g,
		Grid:        grid,
		CH:          ch,
		Benchmarker: benchmark.NewBenchmarker(g, grid, ch),
	}
}

// Enable CORS for web frontend
func enableCORS(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return true
	}
	return false
}

func (s *Server) SetupRoutes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/graph", s.handleGraph)
	mux.HandleFunc("/api/grid", s.handleGrid)
	mux.HandleFunc("/api/grid/custom_route", s.handleCustomGridRoute)
	mux.HandleFunc("/api/grid/benchmark", s.handleCustomGridBenchmark)
	mux.HandleFunc("/api/grid/multi_route", s.handleCustomGridMultiRoute)
	mux.HandleFunc("/api/route", s.handleRoute)
	mux.HandleFunc("/api/multi_route", s.handleMultiRoute)
	mux.HandleFunc("/api/benchmark", s.handleBenchmark)
	mux.HandleFunc("/api/nearest", s.handleNearest)

	// Serve static web frontend with no-cache so Cloudflare does not serve stale assets
	webDir := "./web"
	if _, err := os.Stat(webDir); os.IsNotExist(err) {
		if _, err := os.Stat("../web"); err == nil {
			webDir = "../web"
		}
	}
	fs := http.FileServer(http.Dir(webDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, must-revalidate")
		fs.ServeHTTP(w, r)
	})

	return mux
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}
	resp := map[string]any{
		"status":      "online",
		"nodes":       s.Graph.NodeCount(),
		"edges":       s.Graph.EdgeCount(),
		"ch_ready":    s.CH != nil,
		"grid_width":  s.Grid.Width,
		"grid_height": s.Grid.Height,
		"algorithms": []string{
			"Dijkstra",
			"Bidirektionaler Dijkstra",
			"Standard A*",
			"Bidirektionaler A*",
			"Weighted A*",
			"Jump Point Search (JPS)",
			"Contraction Hierarchies (CH)",
		},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleGraph(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	type NodeDTO struct {
		ID  graph.NodeID `json:"id"`
		Lat float64      `json:"lat"`
		Lon float64      `json:"lon"`
	}
	type EdgeDTO struct {
		From graph.NodeID `json:"from"`
		To   graph.NodeID `json:"to"`
	}

	nodes := make([]NodeDTO, len(s.Graph.Nodes))
	for i, n := range s.Graph.Nodes {
		nodes[i] = NodeDTO{ID: n.ID, Lat: n.Lat, Lon: n.Lon}
	}

	var edges []EdgeDTO
	for _, out := range s.Graph.OutEdges {
		for _, e := range out {
			edges = append(edges, EdgeDTO{From: e.From, To: e.To})
		}
	}

	resp := map[string]any{
		"min_lat": s.Graph.MinLat,
		"max_lat": s.Graph.MaxLat,
		"min_lon": s.Graph.MinLon,
		"max_lon": s.Graph.MaxLon,
		"nodes":   nodes,
		"edges":   edges,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleNearest(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}
	latStr := r.URL.Query().Get("lat")
	lonStr := r.URL.Query().Get("lon")
	lat, err1 := strconv.ParseFloat(latStr, 64)
	lon, err2 := strconv.ParseFloat(lonStr, 64)
	if err1 != nil || err2 != nil {
		http.Error(w, "invalid lat or lon parameter", http.StatusBadRequest)
		return
	}

	insideBounds := (lat >= s.Graph.MinLat && lat <= s.Graph.MaxLat && lon >= s.Graph.MinLon && lon <= s.Graph.MaxLon)
	nodeID, distM := s.Graph.FindNearestNode(lat, lon)
	node := s.Graph.Nodes[nodeID]

	resp := map[string]any{
		"id":            node.ID,
		"lat":           node.Lat,
		"lon":           node.Lon,
		"distance_m":    distM,
		"inside_bounds": insideBounds,
		"min_lat":       s.Graph.MinLat,
		"max_lat":       s.Graph.MaxLat,
		"min_lon":       s.Graph.MinLon,
		"max_lon":       s.Graph.MaxLon,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}


func (s *Server) handleGrid(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.Grid)
}

type CustomGridRouteRequest struct {
	Algorithm       string   `json:"algorithm"`
	Width           int      `json:"width"`
	Height          int      `json:"height"`
	StartX          int      `json:"start_x"`
	StartY          int      `json:"start_y"`
	TargetX         int      `json:"target_x"`
	TargetY         int      `json:"target_y"`
	BlockedCells    [][2]int `json:"blocked_cells"`
	Weight          float64  `json:"weight"`
	RecordTimelapse bool     `json:"record_timelapse"`
}

func (s *Server) handleCustomGridRoute(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CustomGridRouteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Width <= 0 {
		req.Width = 45
	}
	if req.Height <= 0 {
		req.Height = 25
	}
	if req.Weight <= 0 {
		req.Weight = 2.0
	}

	grid := graph.NewGridGraph(req.Width, req.Height, 0, 0, 10.0)
	for _, cell := range req.BlockedCells {
		grid.SetBlocked(cell[0], cell[1], true)
	}

	// Always ensure start and target are unblocked
	grid.SetBlocked(req.StartX, req.StartY, false)
	grid.SetBlocked(req.TargetX, req.TargetY, false)

	startPt := graph.GridPoint{X: req.StartX, Y: req.StartY}
	targetPt := graph.GridPoint{X: req.TargetX, Y: req.TargetY}

	var result *algorithms.PathResult
	switch req.Algorithm {
	case "Jump Point Search (JPS)":
		result = algorithms.JPS(grid, startPt, targetPt, req.RecordTimelapse)
	case "Bidirektionaler Dijkstra":
		result = algorithms.GridBidirectional(grid, startPt, targetPt, 0, req.RecordTimelapse)
	case "Bidirektionaler A*":
		result = algorithms.GridBidirectional(grid, startPt, targetPt, 1.0, req.RecordTimelapse)
	case "Weighted A*":
		result = algorithms.GridAStar(grid, startPt, targetPt, req.Weight, req.RecordTimelapse)
	case "Dijkstra":
		result = algorithms.GridAStar(grid, startPt, targetPt, 0, req.RecordTimelapse)
	default: // Standard A*
		result = algorithms.GridAStar(grid, startPt, targetPt, 1.0, req.RecordTimelapse)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

type CustomGridBenchmarkRequest struct {
	Width        int      `json:"width"`
	Height       int      `json:"height"`
	StartX       int      `json:"start_x"`
	StartY       int      `json:"start_y"`
	TargetX      int      `json:"target_x"`
	TargetY      int      `json:"target_y"`
	BlockedCells [][2]int `json:"blocked_cells"`
	Iterations   int      `json:"iterations"`
}

func (s *Server) handleCustomGridBenchmark(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CustomGridBenchmarkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Width <= 0 {
		req.Width = 45
	}
	if req.Height <= 0 {
		req.Height = 25
	}
	if req.Iterations <= 0 {
		req.Iterations = 5
	}

	grid := graph.NewGridGraph(req.Width, req.Height, 0, 0, 10.0)
	for _, cell := range req.BlockedCells {
		grid.SetBlocked(cell[0], cell[1], true)
	}
	grid.SetBlocked(req.StartX, req.StartY, false)
	grid.SetBlocked(req.TargetX, req.TargetY, false)

	bm := benchmark.NewBenchmarker(s.Graph, grid, nil)
	results := bm.RunGridBenchmark(graph.GridPoint{X: req.StartX, Y: req.StartY}, graph.GridPoint{X: req.TargetX, Y: req.TargetY}, req.Iterations)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}


type RouteRequest struct {
	Algorithm       string  `json:"algorithm"`
	Mode            string  `json:"mode"` // "road" or "grid"
	RoutingMetric   string  `json:"routing_metric"` // "time" or "distance"
	StartLat        float64 `json:"start_lat"`
	StartLon        float64 `json:"start_lon"`
	TargetLat       float64 `json:"target_lat"`
	TargetLon       float64 `json:"target_lon"`
	Weight          float64 `json:"weight"`
	RecordTimelapse bool    `json:"record_timelapse"`
}

func (s *Server) getActiveGraphAndNodes(startLat, startLon, targetLat, targetLon float64, needCH bool) (*graph.Graph, *algorithms.ContractionHierarchies, graph.NodeID, graph.NodeID, []string) {
	// Strictly 100% authentic real-world OSM graph (Leer, Ostfriesland)
	startID, _ := s.Graph.FindNearestNode(startLat, startLon)
	targetID, _ := s.Graph.FindNearestNode(targetLat, targetLon)
	return s.Graph, s.CH, startID, targetID, nil
}

func (s *Server) getActiveGrid(startLat, startLon, targetLat, targetLon float64) (*graph.GridGraph, int, int, int, int) {
	minLat := math.Min(startLat, targetLat)
	maxLat := math.Max(startLat, targetLat)
	minLon := math.Min(startLon, targetLon)
	maxLon := math.Max(startLon, targetLon)

	midLat := (minLat + maxLat) / 2.0
	midLon := (minLon + maxLon) / 2.0
	cosLat := math.Cos(midLat * math.Pi / 180.0)

	latM := math.Max((maxLat-minLat)*111320.0, 80.0)
	lonM := math.Max((maxLon-minLon)*111320.0*cosLat, 80.0)
	maxM := math.Max(latM, lonM)

	gridW, gridH := 70, 70
	// 40% margin around start and target points so they are well inside the grid canvas
	totalSpanM := maxM * 1.8
	cellSize := totalSpanM / float64(gridH)

	originLat := midLat - ((float64(gridH) * cellSize / 2.0) / 111320.0)
	originLon := midLon - ((float64(gridW) * cellSize / 2.0) / (111320.0 * cosLat))

	dynGrid := graph.NewGridGraph(gridW, gridH, originLat, originLon, cellSize)
	dynGrid.GenerateObstacles(0.18)

	startX, startY := dynGrid.FromGeo(startLat, startLon)
	targetX, targetY := dynGrid.FromGeo(targetLat, targetLon)

	// If start and target land on the exact same grid cell, separate them slightly
	if startX == targetX && startY == targetY {
		if targetX+3 < gridW {
			targetX += 3
		} else {
			targetX -= 3
		}
	}

	dynGrid.EnsureConnectivity(startX, startY, targetX, targetY)
	return dynGrid, startX, startY, targetX, targetY
}

func (s *Server) handleRoute(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RouteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Weight <= 0 {
		req.Weight = 2.5
	}

	var result *algorithms.PathResult

	if req.Mode == "grid" || req.Algorithm == "Jump Point Search (JPS)" {
		// Grid mode
		grid, startX, startY, targetX, targetY := s.getActiveGrid(req.StartLat, req.StartLon, req.TargetLat, req.TargetLon)
		startPt := graph.GridPoint{X: startX, Y: startY}
		targetPt := graph.GridPoint{X: targetX, Y: targetY}

		switch req.Algorithm {
		case "Jump Point Search (JPS)":
			result = algorithms.JPS(grid, startPt, targetPt, req.RecordTimelapse)
		case "Bidirektionaler Dijkstra":
			result = algorithms.GridBidirectional(grid, startPt, targetPt, 0, req.RecordTimelapse)
		case "Bidirektionaler A*":
			result = algorithms.GridBidirectional(grid, startPt, targetPt, 1.0, req.RecordTimelapse)
		case "Weighted A*":
			result = algorithms.GridAStar(grid, startPt, targetPt, req.Weight, req.RecordTimelapse)
		case "Dijkstra":
			result = algorithms.GridAStar(grid, startPt, targetPt, 0, req.RecordTimelapse)
		default: // Standard A*
			result = algorithms.GridAStar(grid, startPt, targetPt, 1.0, req.RecordTimelapse)
		}
	} else {
		// Road network mode
		needCH := (req.Algorithm == "Contraction Hierarchies (CH)")
		activeGraph, activeCH, startID, targetID, streets := s.getActiveGraphAndNodes(
			req.StartLat, req.StartLon, req.TargetLat, req.TargetLon, needCH,
		)

		metric := req.RoutingMetric
		if metric != "distance" {
			metric = "time"
		}
		activeGraph.SetCostMetric(metric)

		switch req.Algorithm {
		case "Dijkstra":
			result = algorithms.Dijkstra(activeGraph, startID, targetID, req.RecordTimelapse)
		case "Bidirektionaler Dijkstra":
			result = algorithms.BidirectionalDijkstra(activeGraph, startID, targetID, req.RecordTimelapse)
		case "Standard A*":
			result = algorithms.AStar(activeGraph, startID, targetID, req.RecordTimelapse)
		case "Bidirektionaler A*":
			result = algorithms.BidirectionalAStar(activeGraph, startID, targetID, req.RecordTimelapse)
		case "Weighted A*":
			result = algorithms.WeightedAStar(activeGraph, startID, targetID, req.Weight, req.RecordTimelapse)
		case "Contraction Hierarchies (CH)":
			if activeCH != nil {
				result = activeCH.Query(startID, targetID, req.RecordTimelapse)
			} else {
				result = algorithms.Dijkstra(activeGraph, startID, targetID, req.RecordTimelapse)
			}
		default:
			result = algorithms.AStar(activeGraph, startID, targetID, req.RecordTimelapse)
		}

		if len(result.StreetNames) == 0 && len(streets) > 0 {
			result.StreetNames = streets
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

type BenchmarkRequest struct {
	StartLat   float64 `json:"start_lat"`
	StartLon   float64 `json:"start_lon"`
	TargetLat  float64 `json:"target_lat"`
	TargetLon  float64 `json:"target_lon"`
	Iterations int     `json:"iterations"`
}

func (s *Server) handleBenchmark(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req BenchmarkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Iterations <= 0 {
		req.Iterations = 7
	}

	// Active road and grid graphs
	activeGraph, activeCH, startID, targetID, _ := s.getActiveGraphAndNodes(
		req.StartLat, req.StartLon, req.TargetLat, req.TargetLon, true,
	)
	activeGrid, startX, startY, targetX, targetY := s.getActiveGrid(req.StartLat, req.StartLon, req.TargetLat, req.TargetLon)

	bm := benchmark.NewBenchmarker(activeGraph, activeGrid, activeCH)
	roadResults := bm.RunRoadBenchmark(startID, targetID, req.Iterations)
	gridResults := bm.RunGridBenchmark(graph.GridPoint{X: startX, Y: startY}, graph.GridPoint{X: targetX, Y: targetY}, req.Iterations)

	startNode := activeGraph.Nodes[startID]
	targetNode := activeGraph.Nodes[targetID]

	suiteResult := benchmark.BenchmarkSuiteResult{
		Timestamp:    time.Now().Format(time.RFC3339),
		Iterations:   req.Iterations,
		StartNodeID:  startID,
		TargetNodeID: targetID,
		StartCoord:   [2]float64{startNode.Lat, startNode.Lon},
		TargetCoord:  [2]float64{targetNode.Lat, targetNode.Lon},
		RoadResults:  roadResults,
		GridResults:  gridResults,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(suiteResult)
}

type MultiRouteRequest struct {
	Mode            string  `json:"mode"`
	RoutingMetric   string  `json:"routing_metric"` // "time" or "distance"
	StartLat        float64 `json:"start_lat"`
	StartLon        float64 `json:"start_lon"`
	TargetLat       float64 `json:"target_lat"`
	TargetLon       float64 `json:"target_lon"`
	Weight          float64 `json:"weight"`
	RecordTimelapse bool    `json:"record_timelapse"`
	Iterations      int     `json:"iterations"`
}

func (s *Server) handleMultiRoute(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req MultiRouteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Weight <= 0 {
		req.Weight = 2.5
	}
	if req.Iterations <= 0 {
		req.Iterations = 5
	}

	activeGraph, activeCH, startID, targetID, streets := s.getActiveGraphAndNodes(
		req.StartLat, req.StartLon, req.TargetLat, req.TargetLon, true,
	)

	metric := req.RoutingMetric
	if metric != "distance" {
		metric = "time"
	}
	activeGraph.SetCostMetric(metric)

	// 1. Calculate all 6 road algorithms with timelapse
	dRes := algorithms.Dijkstra(activeGraph, startID, targetID, req.RecordTimelapse)
	biDRes := algorithms.BidirectionalDijkstra(activeGraph, startID, targetID, req.RecordTimelapse)
	aRes := algorithms.AStar(activeGraph, startID, targetID, req.RecordTimelapse)
	biARes := algorithms.BidirectionalAStar(activeGraph, startID, targetID, req.RecordTimelapse)
	waRes := algorithms.WeightedAStar(activeGraph, startID, targetID, req.Weight, req.RecordTimelapse)
	var chRes *algorithms.PathResult
	if activeCH != nil {
		chRes = activeCH.Query(startID, targetID, req.RecordTimelapse)
	} else {
		chRes = algorithms.Dijkstra(activeGraph, startID, targetID, req.RecordTimelapse)
	}

	if len(streets) > 0 {
		if len(dRes.StreetNames) == 0 { dRes.StreetNames = streets }
		if len(biDRes.StreetNames) == 0 { biDRes.StreetNames = streets }
		if len(aRes.StreetNames) == 0 { aRes.StreetNames = streets }
		if len(biARes.StreetNames) == 0 { biARes.StreetNames = streets }
		if len(waRes.StreetNames) == 0 { waRes.StreetNames = streets }
		if len(chRes.StreetNames) == 0 { chRes.StreetNames = streets }
	}

	resultsMap := map[string]*algorithms.PathResult{
		"Dijkstra":                     dRes,
		"Bidirektionaler Dijkstra":     biDRes,
		"Standard A*":                 aRes,
		"Bidirektionaler A*":          biARes,
		"Weighted A*":                 waRes,
		"Contraction Hierarchies (CH)": chRes,
	}

	// 2. Measure benchmark metrics under identical conditions
	bm := benchmark.NewBenchmarker(activeGraph, nil, activeCH)
	metrics := bm.RunRoadBenchmark(startID, targetID, req.Iterations)

	resp := map[string]any{
		"mode":       "road",
		"results":    resultsMap,
		"metrics":    metrics,
		"iterations": req.Iterations,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

type CustomGridMultiRouteRequest struct {
	Width           int      `json:"width"`
	Height          int      `json:"height"`
	StartX          int      `json:"start_x"`
	StartY          int      `json:"start_y"`
	TargetX         int      `json:"target_x"`
	TargetY         int      `json:"target_y"`
	BlockedCells    [][2]int `json:"blocked_cells"`
	Weight          float64  `json:"weight"`
	RecordTimelapse bool     `json:"record_timelapse"`
	Iterations      int      `json:"iterations"`
}

func (s *Server) handleCustomGridMultiRoute(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CustomGridMultiRouteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Width <= 0 {
		req.Width = 44
	}
	if req.Height <= 0 {
		req.Height = 24
	}
	if req.Weight <= 0 {
		req.Weight = 2.0
	}
	if req.Iterations <= 0 {
		req.Iterations = 5
	}

	grid := graph.NewGridGraph(req.Width, req.Height, 0, 0, 10.0)
	for _, cell := range req.BlockedCells {
		grid.SetBlocked(cell[0], cell[1], true)
	}
	grid.SetBlocked(req.StartX, req.StartY, false)
	grid.SetBlocked(req.TargetX, req.TargetY, false)

	startPt := graph.GridPoint{X: req.StartX, Y: req.StartY}
	targetPt := graph.GridPoint{X: req.TargetX, Y: req.TargetY}

	// 1. Calculate all 6 grid algorithms with timelapse
	dRes := algorithms.GridAStar(grid, startPt, targetPt, 0, req.RecordTimelapse)
	biDRes := algorithms.GridBidirectional(grid, startPt, targetPt, 0, req.RecordTimelapse)
	aRes := algorithms.GridAStar(grid, startPt, targetPt, 1.0, req.RecordTimelapse)
	biARes := algorithms.GridBidirectional(grid, startPt, targetPt, 1.0, req.RecordTimelapse)
	waRes := algorithms.GridAStar(grid, startPt, targetPt, req.Weight, req.RecordTimelapse)
	jpsRes := algorithms.JPS(grid, startPt, targetPt, req.RecordTimelapse)

	resultsMap := map[string]*algorithms.PathResult{
		"Dijkstra":                 dRes,
		"Bidirektionaler Dijkstra": biDRes,
		"Standard A*":             aRes,
		"Bidirektionaler A*":      biARes,
		"Weighted A*":             waRes,
		"Jump Point Search (JPS)":  jpsRes,
	}

	// 2. Measure benchmark metrics under identical conditions
	bm := benchmark.NewBenchmarker(nil, grid, nil)
	metrics := bm.RunGridBenchmark(startPt, targetPt, req.Iterations)

	resp := map[string]any{
		"mode":       "grid",
		"results":    resultsMap,
		"metrics":    metrics,
		"iterations": req.Iterations,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *Server) Start(port int) error {
	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("[Backend] Server listening on http://localhost%s\n", addr)
	return http.ListenAndServe(addr, s.SetupRoutes())
}
