package main

// Пишите тесты в этом файле

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{
			name: "positive size",
			size: 10,
			want: 10,
		},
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.want {
				t.Fatalf("expected length %d, got %d", tt.want, len(result))
			}
			for _, value := range result {
				if value <= 0 {
					t.Fatalf("expected positive number, got %d", value)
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
			name: "nil slice",
			data: nil,
			want: 0,
		},
		{
			name: "sorted slice",
			data: []int{1, 2, 3, 4, 5},
			want: 5,
		},
		{
			name: "one element",
			data: []int{7},
			want: 7,
		},
		{
			name: "serveral elements",
			data: []int{1, 7, 3, 9, 5},
			want: 9,
		},
		{
			name: "same elements",
			data: []int{4, 4, 4, 4},
			want: 4,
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
			name: "nil slice",
			data: nil,
			want: 0,
		},
		{
			name: "one element",
			data: []int{56},
			want: 56,
		},
		{
			name: "less than chunks",
			data: []int{4, 9, 3, 6},
			want: 9,
		},
		{
			name: "exactly divisible by chunks",
			data: []int{1, 4, 3, 9, 2, 8, 5, 7},
			want: 9,
		},
		{
			name: "not divisible by chunks",
			data: []int{1, 3, 5, 9, 2, 4, 8, 7, 10, 6, 11},
			want: 11,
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
