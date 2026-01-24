package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	data := generateRandomElements(100)
	if len(data) != 100 {
		t.Errorf("expected 100 elemets, got %d", len(data))
	}
	if len(generateRandomElements(0)) != 0 {
		t.Errorf("for size=0 expected empty slice")
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		input []int
		want  int
	}{
		{[]int{}, 0},             // Zero element
		{[]int{5}, 5},            // One element
		{[]int{1, 2, 3}, 3},      // Last element max
		{[]int{10, 2, 7, 3}, 10}, // First element max
	}

	for _, tt := range tests {
		got := maximum(tt.input)
		if got != tt.want {
			t.Errorf("maximum(%v) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestMaxChunks(t *testing.T) {
	data := []int{1, 2, 3, 99, 5, 7, 42, 88}
	got := maxChunks(data)
	if got != 99 {
		t.Errorf("maxChunks() = %d, want 99", got)
	}
	if maxChunks([]int{}) != 0 {
		t.Errorf("for empty expected 0")
	}
}
