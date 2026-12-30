package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{name: "zero size", size: 0},
		{name: "negative size", size: -10},
		{name: "one element", size: 1},
		{name: "small slice", size: 10},
		{name: "large slice", size: 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if tt.size <= 0 {
				if len(got) != 0 {
					t.Fatalf("generateRandomElements(%d) = %v, want empty slice", tt.size, got)
				}
				return
			}
			if len(got) != tt.size {
				t.Fatalf("generateRandomElements(%d) length = %d, want %d", tt.size, len(got), tt.size)
			}
			for i, value := range got {
				if value <= 0 {
					t.Fatalf("generateRandomElements(%d)[%d] = %d, want positive value", tt.size, i, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "one element", data: []int{42}, want: 42},
		{name: "one negative element", data: []int{-5}, want: -5},
		{name: "positive elements", data: []int{1, 2, 3, 2, 1}, want: 3},
		{name: "max at beginning", data: []int{100, 1, 2, 3}, want: 100},
		{name: "max at end", data: []int{1, 2, 3, 100}, want: 100},
		{name: "negative elements", data: []int{-10, -3, -7}, want: -3},
		{name: "duplicates", data: []int{5, 5, 5}, want: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Fatalf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	sizes := []int{0, 1, 2, 5, 7, 8, 9, 15, 16, 17, 100, 12345}
	for _, size := range sizes {
		if size == 0 {
			if got := maxChunks(nil); got != 0 {
				t.Fatalf("maxChunks(nil) = %d, want 0", got)
			}
			continue
		}
		// Максимум по очереди ставим в начало, середину и конец слайса,
		// чтобы проверить разные чанки, включая остаток.
		positions := []int{0, size / 2, size - 1}
		for _, pos := range positions {
			data := generateRandomElements(size)
			data[pos] = 5_000_000
			want := maximum(data)
			if got := maxChunks(data); got != want {
				t.Fatalf("maxChunks for size %d, max at %d = %d, want %d", size, pos, got, want)
			}
		}
	}
}

func TestMaxChunksNegativeValues(t *testing.T) {
	data := []int{-100, -50, -200, -1, -300, -400, -500, -600, -700, -800, -900}
	if got, want := maxChunks(data), -1; got != want {
		t.Fatalf("maxChunks(%v) = %d, want %d", data, got, want)
	}
}
