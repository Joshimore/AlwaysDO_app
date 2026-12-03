package todo

import "testing"

func TestNextID(t *testing.T) {
	tasks := []Task{
		{ID: 1},
		{ID: 3},
		{ID: 7},
	}

	got := NextID(tasks)
	want := 8

	if got != want {
		t.Errorf("NextID() = %d; want %d", got, want)
	}
}

func TestNextIDEmpty(t *testing.T) {
	tasks := []Task{}

	got := NextID(tasks)
	want := 1

	if got != want {
		t.Errorf("NextID() = %d; want %d", got, want)
	}
}
