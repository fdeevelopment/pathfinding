package algorithms

import (
	"testing"

	"pathfinding-backend/graph"
)

func TestJPSNoCornerCuttingTwoDiagonalBlocks(t *testing.T) {
	// Grid 5x5
	grid := graph.NewGridGraph(5, 5, 0, 0, 10.0)

	// Block (1, 0) and (0, 1) - touching corners diagonally
	// .  [B] .
	// [B] .  .
	grid.SetBlocked(1, 0, true)
	grid.SetBlocked(0, 1, true)

	start := graph.GridPoint{X: 0, Y: 0}
	target := graph.GridPoint{X: 1, Y: 1}

	res := JPS(grid, start, target, false)
	if res.Found {
		t.Fatalf("JPS squeezed diagonally through two blocks touching corners! Path: %v", res.GridPath)
	}
	t.Logf("PASS: JPS correctly recognized impassable diagonal barrier (Found=false)")
}

func TestJPSNoCornerCuttingSingleBlock(t *testing.T) {
	// Grid 5x5
	grid := graph.NewGridGraph(5, 5, 0, 0, 10.0)

	// Block only (1, 0)
	// (0, 1) is free, (1, 1) is target
	// (0, 0) -> (1, 1) directly would cut corner of (1, 0)
	grid.SetBlocked(1, 0, true)

	start := graph.GridPoint{X: 0, Y: 0}
	target := graph.GridPoint{X: 1, Y: 1}

	res := JPS(grid, start, target, false)
	if !res.Found {
		t.Fatalf("JPS should find path around block via (0, 1)")
	}

	// Verify that the path does NOT directly step from (0,0) to (1,1)
	for i := 0; i < len(res.GridPath)-1; i++ {
		p1 := res.GridPath[i]
		p2 := res.GridPath[i+1]
		if p1.X == 0 && p1.Y == 0 && p2.X == 1 && p2.Y == 1 {
			t.Fatalf("JPS cut corner! Directly jumped from (0,0) to (1,1) while (1,0) is blocked!")
		}
	}
	t.Logf("PASS: JPS avoided corner cutting on single block. Path: %v", res.GridPath)
}

func TestJPSNoCornerCuttingOtherDiagonalOrientation(t *testing.T) {
	// Grid 2x2: completely enclosed diagonal blocks
	// [B] .
	// .  [B]
	grid2x2 := graph.NewGridGraph(2, 2, 0, 0, 10.0)
	grid2x2.SetBlocked(0, 0, true)
	grid2x2.SetBlocked(1, 1, true)

	start2 := graph.GridPoint{X: 1, Y: 0}
	target2 := graph.GridPoint{X: 0, Y: 1}

	res2 := JPS(grid2x2, start2, target2, false)
	if res2.Found {
		t.Fatalf("JPS squeezed diagonally through 2x2 barrier! Path: %v", res2.GridPath)
	}
	t.Logf("PASS: JPS correctly found no path on 2x2 diagonal barrier")

	// Grid 5x5: path around exists
	grid5x5 := graph.NewGridGraph(5, 5, 0, 0, 10.0)
	grid5x5.SetBlocked(0, 0, true)
	grid5x5.SetBlocked(1, 1, true)

	res5 := JPS(grid5x5, start2, target2, false)
	if !res5.Found {
		t.Fatalf("JPS should find path around barrier on 5x5 grid")
	}
	// Verify that the path does NOT directly step from (1,0) to (0,1)
	for i := 0; i < len(res5.GridPath)-1; i++ {
		p1 := res5.GridPath[i]
		p2 := res5.GridPath[i+1]
		if (p1.X == 1 && p1.Y == 0 && p2.X == 0 && p2.Y == 1) || (p1.X == 0 && p1.Y == 1 && p2.X == 1 && p2.Y == 0) {
			t.Fatalf("JPS cut diagonal corner between (1,0) and (0,1)! Path: %v", res5.GridPath)
		}
	}
	t.Logf("PASS: JPS walked around diagonal barrier without corner cutting: %v", res5.GridPath)
}

func TestJPSMatchesAStarRandomGrids(t *testing.T) {
	grid := graph.NewGridGraph(20, 20, 0, 0, 10.0)
	grid.GenerateObstacles(0.25)

	start := graph.GridPoint{X: 0, Y: 0}
	target := graph.GridPoint{X: 19, Y: 19}
	grid.SetBlocked(start.X, start.Y, false)
	grid.SetBlocked(target.X, target.Y, false)

	aRes := GridAStar(grid, start, target, 1.0, false)
	jRes := JPS(grid, start, target, false)

	if aRes.Found != jRes.Found {
		t.Fatalf("Found status mismatch: A*=%v, JPS=%v", aRes.Found, jRes.Found)
	}
	if aRes.Found {
		diff := aRes.TotalDistance - jRes.TotalDistance
		if diff < -0.01 || diff > 0.01 {
			t.Fatalf("Distance mismatch: A*=%.2f, JPS=%.2f", aRes.TotalDistance, jRes.TotalDistance)
		}
		t.Logf("PASS: A* and JPS returned identical distance: %.2fm", jRes.TotalDistance)
	}
}

