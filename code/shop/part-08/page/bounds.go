package page

// Bounds applies the paging rules to an offset and limit: a limit of 0 or
// less means 20, no page holds more than 100, and a negative offset means
// 0. A database store uses it to build OFFSET and LIMIT, so every store
// pages the same way Of does.
func Bounds(offset, limit int) (int, int) {
	if limit <= 0 {
		limit = defaultLimit
	}
	return max(offset, 0), min(limit, maxLimit)
}
