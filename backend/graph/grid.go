package graph

import (
	"math"
	"math/rand"
)

// GridPoint represents an integer coordinate on a 2D uniform grid.
type GridPoint struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// GridGraph represents a uniform 2D grid where cells are either walkable or obstacles.
type GridGraph struct {
	Width    int      `json:"width"`
	Height   int      `json:"height"`
	Blocked  [][]bool `json:"blocked"` // true if blocked / obstacle

	// Geographic bounding box for mapping the grid onto a real map
	OriginLat float64 `json:"origin_lat"`
	OriginLon float64 `json:"origin_lon"`
	CellSizeM float64 `json:"cell_size_m"` // size of each cell in meters
}

// NewGridGraph creates a grid graph of given dimensions.
func NewGridGraph(width, height int, originLat, originLon, cellSizeM float64) *GridGraph {
	blocked := make([][]bool, height)
	for y := 0; y < height; y++ {
		blocked[y] = make([]bool, width)
	}
	return &GridGraph{
		Width:     width,
		Height:    height,
		Blocked:   blocked,
		OriginLat: originLat,
		OriginLon: originLon,
		CellSizeM: cellSizeM,
	}
}

// InBounds returns true if (x, y) is within grid dimensions.
func (g *GridGraph) InBounds(x, y int) bool {
	return x >= 0 && x < g.Width && y >= 0 && y < g.Height
}

// IsWalkable returns true if (x, y) is inside the grid and not an obstacle.
func (g *GridGraph) IsWalkable(x, y int) bool {
	return g.InBounds(x, y) && !g.Blocked[y][x]
}

// SetBlocked marks a cell as obstacle or passable.
func (g *GridGraph) SetBlocked(x, y int, blocked bool) {
	if g.InBounds(x, y) {
		g.Blocked[y][x] = blocked
	}
}

// ToGeo converts grid (x, y) to geographic (lat, lon).
func (g *GridGraph) ToGeo(x, y int) (float64, float64) {
	dLat := (float64(y) * g.CellSizeM) / 111320.0
	cosLat := math.Cos(g.OriginLat * math.Pi / 180.0)
	dLon := (float64(x) * g.CellSizeM) / (111320.0 * cosLat)
	return g.OriginLat + dLat, g.OriginLon + dLon
}

// FromGeo converts geographic (lat, lon) to nearest grid (x, y).
func (g *GridGraph) FromGeo(lat, lon float64) (int, int) {
	cosLat := math.Cos(g.OriginLat * math.Pi / 180.0)
	dLatM := (lat - g.OriginLat) * 111320.0
	dLonM := (lon - g.OriginLon) * (111320.0 * cosLat)

	x := int(math.Round(dLonM / g.CellSizeM))
	y := int(math.Round(dLatM / g.CellSizeM))

	if x < 0 {
		x = 0
	}
	if x >= g.Width {
		x = g.Width - 1
	}
	if y < 0 {
		y = 0
	}
	if y >= g.Height {
		y = g.Height - 1
	}
	return x, y
}

// GenerateObstacles generates realistic obstacles (buildings, lakes, blocks) with a deterministic seed.
func (g *GridGraph) GenerateObstacles(density float64) {
	rng := rand.New(rand.NewSource(1337))

	// Generate clusters of obstacles (buildings)
	numClusters := int(float64(g.Width*g.Height) * density / 25.0)
	for i := 0; i < numClusters; i++ {
		cx := rng.Intn(g.Width)
		cy := rng.Intn(g.Height)
		bWidth := 2 + rng.Intn(4)
		bHeight := 2 + rng.Intn(4)

		for dy := 0; dy < bHeight; dy++ {
			for dx := 0; dx < bWidth; dx++ {
				nx := cx + dx
				ny := cy + dy
				if g.InBounds(nx, ny) {
					// Leave perimeter roads open
					if nx > 1 && nx < g.Width-2 && ny > 1 && ny < g.Height-2 {
						g.Blocked[ny][nx] = true
					}
				}
			}
		}
	}
}

// EnsureConnectivity guarantees a reachable path between start and target on the grid
// by opening a 5x5 clearance zone around both points and ensuring an unobstructed corridor.
func (g *GridGraph) EnsureConnectivity(startX, startY, targetX, targetY int) {
	// 1. Unblock 5x5 zone around start and target to prevent being walled-in by obstacles
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			g.SetBlocked(startX+dx, startY+dy, false)
			g.SetBlocked(targetX+dx, targetY+dy, false)
		}
	}

	// 2. Clear a direct walkable corridor so reachability is 100% mathematically guaranteed
	cx, cy := startX, startY
	for cx != targetX || cy != targetY {
		g.SetBlocked(cx, cy, false)
		if cx < targetX {
			cx++
		} else if cx > targetX {
			cx--
		}
		g.SetBlocked(cx, cy, false)
		if cy < targetY {
			cy++
		} else if cy > targetY {
			cy--
		}
		g.SetBlocked(cx, cy, false)
	}
	g.SetBlocked(targetX, targetY, false)
}

