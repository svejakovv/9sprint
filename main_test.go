package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int // ожидаемая длина слайса
	}{
		{
			name: "Positive size",
			size: 100,
			want: 100,
		},
		{
			name: "Zero size",
			size: 0,
			want: 0,
		},
		{
			name: "Negative size",
			size: -10,
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.want {
				t.Errorf("generateRandomElements() returned slice of length %v, want %v", len(got), tt.want)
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
			name: "Normal slice",
			data: []int{10, 50, 20, 90, 30},
			want: 90,
		},
		{
			name: "Empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "Single element",
			data: []int{42},
			want: 42,
		},
		{
			name: "All identical elements",
			data: []int{5, 5, 5, 5},
			want: 5,
		},
		{
			name: "Negative elements",
			data: []int{-10, -50, -20, -5},
			want: -5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum() = %v, want %v", got, tt.want)
			}
		})
	}
}
