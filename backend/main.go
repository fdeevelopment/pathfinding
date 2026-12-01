package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"pathfinding-backend/algorithms"
	"pathfinding-backend/graph"
	"pathfinding-backend/server"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("🚀 Pathfinding Benchmark & Visualization Backend")
	fmt.Println("==================================================")

	// Center on Leer (Ostfriesland): Lat 53.2314, Lon 7.4642
	fmt.Println("[1/3] Loading REAL OpenStreetMap road network (Leer, Ostfriesland)...")
	osmPath := "data/leer_real_osm.json"
	if envPath := os.Getenv("OSM_PATH"); envPath != "" {
		osmPath = envPath
	}
	roadGraph, err := graph.LoadRealOSMGraph(osmPath)
	if err != nil {
		log.Fatalf("Could not load real OSM graph for Leer: %v", err)
	} else {
		fmt.Printf("      ✓ Real OSM Road Graph (Leer, Ostfriesland) loaded: %d nodes, %d edges\n", roadGraph.NodeCount(), roadGraph.EdgeCount())
		fmt.Printf("        Bounds: Lat [%.5f, %.5f], Lon [%.5f, %.5f]\n", roadGraph.MinLat, roadGraph.MaxLat, roadGraph.MinLon, roadGraph.MaxLon)
	}

	fmt.Println("[2/3] Generating uniform 2D grid map with obstacles for JPS benchmark...")
	gridWidth := 80
	gridHeight := 80
	dLat := roadGraph.MaxLat - roadGraph.MinLat
	cellSizeM := (dLat * 111320.0) / float64(gridHeight)
	gridGraph := graph.NewGridGraph(gridWidth, gridHeight, roadGraph.MinLat, roadGraph.MinLon, cellSizeM)
	gridGraph.GenerateObstacles(0.22) // 22% building density
	fmt.Printf("      ✓ Grid graph built: %dx%d (%d cells), Cell size: %.1f m\n", gridWidth, gridHeight, gridWidth*gridHeight, cellSizeM)

	fmt.Println("[3/3] Preprocessing Contraction Hierarchies (CH) shortcuts & node ordering...")
	ch := algorithms.PreprocessCH(roadGraph)
	shortcutCount := 0
	for _, up := range ch.UpEdges {
		for _, e := range up {
			if e.IsShortcut {
				shortcutCount++
			}
		}
	}
	fmt.Printf("      ✓ CH preprocessed in %v: %d shortcuts added\n", ch.PreprocTime, shortcutCount)

	srv := server.NewServer(roadGraph, gridGraph, ch)
	port := 8088
	if envPort := os.Getenv("PORT"); envPort != "" {
		if p, err := strconv.Atoi(envPort); err == nil && p > 0 {
			port = p
		}
	}
	fmt.Printf("\n✨ API ready on http://localhost:%d\n", port)
	fmt.Println("   Endpoints:")
	fmt.Println("     - GET  /api/status")
	fmt.Println("     - GET  /api/graph")
	fmt.Println("     - GET  /api/grid")
	fmt.Println("     - POST /api/route")
	fmt.Println("     - POST /api/benchmark")

	if err := srv.Start(port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
