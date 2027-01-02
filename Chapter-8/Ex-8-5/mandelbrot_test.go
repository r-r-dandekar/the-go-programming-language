package main

import (
	"fmt"
	"io"
	"testing"
)

func BenchmarkMandelbrot(b *testing.B) {
	type benchCase struct {
		name     string
		bounds   imgBounds
		maxIters int
	}
	var cases []benchCase
	// 256, 1024, 2048,
	for _, res := range []int{4096} {
		for _, gr := range []int{1, 2, 3, 5, 7, 10, 15, 20, 25, 35, 50, 75, 100, 150, 200, 250, 350, 500, 750, 1000} {
			name := fmt.Sprintf("mandel_res%d_gr%d", res, gr)
			bounds := imgBounds{-2, -2, 2, 2, res, res}
			cases = append(cases, benchCase{name, bounds, gr})
		}
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				mandelbrot(tc.bounds, tc.maxIters, io.Discard)
			}
		})
	}
}
