package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{
			name: "zero size",
			size: 0,
			want: 0,
		},
		{
			name: "negative size",
			size: -5,
			want: 0,
		},
		{
			name: "positive size",
			size: 10,
			want: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)

			if len(result) != tt.want {
				t.Fatalf("expected length %d, got %d", tt.want, len(result))
			}

			for _, v := range result {
				if v <= 0 {
					t.Fatalf("expected only positive numbers, got %d", v)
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
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "one element",
			data: []int{7},
			want: 7,
		},
		{
			name: "many elements",
			data: []int{1, 5, 3, 9, 2},
			want: 9,
		},
		{
			name: "all equal",
			data: []int{4, 4, 4, 4},
			want: 4,
		},
		{
			name: "max at first position",
			data: []int{10, 2, 3, 4},
			want: 10,
		},
		{
			name: "max at last position",
			data: []int{1, 2, 3, 15},
			want: 15,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			if result != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, result)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "one element",
			data: []int{11},
			want: 11,
		},
		{
			name: "less than chunks",
			data: []int{2, 8, 1},
			want: 8,
		},
		{
			name: "exact chunks",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8},
			want: 8,
		},
		{
			name: "not divisible by chunks",
			data: []int{1, 9, 3, 4, 12, 6, 7, 8, 15, 10},
			want: 15,
		},
		{
			name: "many elements",
			data: []int{5, 17, 2, 99, 34, 18, 77, 1, 3, 88, 45},
			want: 99,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			if result != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, result)
			}
		})
	}
}
