package internal

import (
	"container/heap"
	"testing"
)

func TestShortestPathSelectorQueue(t *testing.T) {
	selector := &ShortestPathSelector{}

	queue := make(PriorityQueue, 0)
	heap.Init(&queue)

	states := []Interpreter{
		{Steps: 10},
		{Steps: 3},
		{Steps: 15},
		{Steps: 1},
		{Steps: 7},
	}

	for _, state := range states {
		heap.Push(&queue, &Item{
			value:    state,
			priority: selector.CalculatePriority(state),
		})
	}

	expected := []int{1, 3, 7, 10, 15}

	for _, want := range expected {
		item := heap.Pop(&queue).(*Item)

		if item.value.Steps != want {
			t.Errorf(
				"Steps = %d, want %d",
				item.value.Steps,
				want,
			)
		}
	}

	if queue.Len() != 0 {
		t.Errorf("expected empty queue, got %d items", queue.Len())
	}
}
