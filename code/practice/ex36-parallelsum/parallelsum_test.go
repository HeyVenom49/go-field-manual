package parallelsum

import "testing"

func TestParallelSum(t *testing.T) {
	nums := make([]int, 10_000)
	want := 0
	for i := range nums {
		nums[i] = i - 3_000
		want += nums[i]
	}
	for _, parts := range []int{1, 4, 7, 100, 20_000} {
		if got := ParallelSum(nums, parts); got != want {
			t.Errorf("ParallelSum(nums, %d) = %d, want %d", parts, got, want)
		}
	}
}

func TestParallelSumEdges(t *testing.T) {
	if got := ParallelSum(nil, 4); got != 0 {
		t.Errorf("ParallelSum(nil, 4) = %d, want 0", got)
	}
	if got := ParallelSum([]int{1, 2, 3}, 0); got != 6 {
		t.Errorf("parts = 0 should mean one part: got %d, want 6", got)
	}
}
