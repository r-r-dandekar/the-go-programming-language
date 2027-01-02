// Mandelbrot emits a PNG image of the Mandelbrot fractal
package main

import (
	"image"
	"image/color"
	"image/png"
	"io"
	"math/cmplx"
	"os"
	"sync"
)

type pair struct {
	px int
	py int
}
type imgPixel struct {
	px    int
	py    int
	color color.RGBA
}
type imgBounds struct {
	xmin   float64
	ymin   float64
	xmax   float64
	ymax   float64
	width  int
	height int
}

func main() {
	b := imgBounds{-2, -2, +2, +2, 8192, 8192}
	mandelbrot(b, 100, os.Stdout)
}

func mandelbrot(b imgBounds, maxGoRoutines int, w io.Writer) {
	totalPixels := b.width * b.height

	pixelsLeft := make(chan pair, totalPixels)
	pixelsDone := make(chan imgPixel, totalPixels)

	var wg sync.WaitGroup

	img := image.NewRGBA(image.Rect(0, 0, b.width, b.height))
	for py := 0; py < b.height; py++ {
		for px := 0; px < b.width; px++ {
			wg.Add(1)
			pixelsLeft <- pair{px, py}
		}
	}
	for i := 0; i < maxGoRoutines; i++ {
		go func() {
			for true {
				pair := <-pixelsLeft
				computePixel(pair.px, pair.py, b, pixelsDone)
				wg.Done()
			}
		}()
	}
	go func() {
		wg.Wait()
		close(pixelsDone)
	}()
	for p := range pixelsDone {
		img.Set(p.px, p.py, p.color)
	}
	png.Encode(w, img)
}

func computePixel(px, py int, b imgBounds, c chan<- imgPixel) {
	y := float64(py)/float64(b.height)*(b.ymax-b.ymin) + b.ymin
	x := float64(px)/float64(b.width)*(b.xmax-b.xmin) + b.xmin
	// Supersampling
	samples := []color.Color{}
	superX := 2
	superY := 2
	for i := 0; i < superX; i++ {
		for j := 0; j < superY; j++ {
			i_scaled := float64(i) / float64(superX) / float64(b.width) * (b.xmax - b.xmin)
			j_scaled := float64(j) / float64(superY) / float64(b.height) * (b.ymax - b.ymin)
			z := complex(x+i_scaled, y+j_scaled)
			samples = append(samples, mandelbrotPixel(z))
		}
	}
	pixel := averageColor(samples)
	c <- imgPixel{px, py, pixel}
}

func mandelbrotPixel(z complex128) color.Color {
	const iterations = 200
	const contrast = 15

	var v complex128
	for n := uint8(0); n < iterations; n++ {
		v = v*v + z
		if cmplx.Abs(v) > 2 {
			var red uint8 = min(255, n*contrast)
			var green uint8 = min(255, n*contrast)
			var blue uint8 = 255 - red
			return color.RGBA{red, green, blue, 255}
		}
	}
	return color.Black
}

// averageColor takes a slice of color.Color and returns an averaged color.RGBA
func averageColor(colors []color.Color) color.RGBA {
	if len(colors) == 0 {
		return color.RGBA{0, 0, 0, 255}
	}

	var sumR, sumG, sumB, sumA uint64

	for _, c := range colors {
		// RGBA() returns values in the range [0, 65535]
		r, g, b, a := c.RGBA()
		sumR += uint64(r)
		sumG += uint64(g)
		sumB += uint64(b)
		sumA += uint64(a)
	}

	count := uint64(len(colors))

	// Average the 16-bit components and shift right by 8
	// to convert them down to standard 8-bit values (0 - 255)
	avgR := uint8((sumR / count) >> 8)
	avgG := uint8((sumG / count) >> 8)
	avgB := uint8((sumB / count) >> 8)
	avgA := uint8((sumA / count) >> 8)

	return color.RGBA{R: avgR, G: avgG, B: avgB, A: avgA}
}
