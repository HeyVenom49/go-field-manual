package patterns

// ShortestPathGrid returns the fewest moves (up, down, left, right) from
// the top-left to the bottom-right cell, avoiding '#' walls, or -1.
// Pattern: BFS with a queue. It explores in rings of increasing distance,
// so the first time it reaches the target is the shortest path. O(rows×cols).
func ShortestPathGrid(grid []string) int {
	rows, cols := len(grid), len(grid[0])
	if grid[0][0] == '#' || grid[rows-1][cols-1] == '#' {
		return -1
	}
	type cell struct{ r, c int }
	dist := map[cell]int{{0, 0}: 0}
	queue := []cell{{0, 0}} // a slice as a FIFO queue
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == (cell{rows - 1, cols - 1}) {
			return dist[cur]
		}
		for _, d := range [4]cell{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			next := cell{cur.r + d.r, cur.c + d.c}
			if next.r < 0 || next.r >= rows || next.c < 0 || next.c >= cols || grid[next.r][next.c] == '#' {
				continue
			}
			if _, seen := dist[next]; !seen {
				dist[next] = dist[cur] + 1
				queue = append(queue, next)
			}
		}
	}
	return -1
}
