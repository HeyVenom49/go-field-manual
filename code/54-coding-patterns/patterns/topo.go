package patterns

// CourseOrder returns an order to take n courses given {course, prereq}
// pairs, or nil if there's a cycle.
// Pattern: topological sort (Kahn's algorithm). Repeatedly take a course
// with no remaining prerequisites. Leftover courses mean a cycle. O(V+E).
func CourseOrder(n int, prereq [][2]int) []int {
	after := make([][]int, n) // prereq → courses it unlocks
	indegree := make([]int, n)
	for _, p := range prereq {
		after[p[1]] = append(after[p[1]], p[0])
		indegree[p[0]]++
	}
	var queue, order []int
	for c := range n {
		if indegree[c] == 0 {
			queue = append(queue, c)
		}
	}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		order = append(order, c)
		for _, next := range after[c] {
			if indegree[next]--; indegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	if len(order) < n {
		return nil // some courses never reached indegree 0: a cycle
	}
	return order
}
