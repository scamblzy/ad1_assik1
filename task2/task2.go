package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

var ErrEmpty = errors.New("no ratings")

func Mean(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}

	sum := 0.0
	for i := 0; i < len(xs); i++ {
		sum = sum + xs[i]
	}

	return sum / float64(len(xs)), nil
}

func Median(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}

	sorted := make([]float64, len(xs))
	copy(sorted, xs)
	sort.Float64s(sorted)

	mid := len(sorted) / 2

	if len(sorted)%2 == 1 {
		return sorted[mid], nil
	}

	return (sorted[mid-1] + sorted[mid]) / 2, nil
}

func MinMax(xs []float64) (float64, float64, error) {
	if len(xs) == 0 {
		return 0, 0, ErrEmpty
	}

	lo := xs[0]
	hi := xs[0]

	for i := 0; i < len(xs); i++ {
		if xs[i] < lo {
			lo = xs[i]
		}
		if xs[i] > hi {
			hi = xs[i]
		}
	}

	return lo, hi, nil
}

func Histogram(xs []float64) [5]int {
	var h [5]int

	for i := 0; i < len(xs); i++ {
		r := int(math.Round(xs[i]))

		if r >= 1 && r <= 5 {
			h[r-1] = h[r-1] + 1
		}
	}

	return h
}

func TopN(xs []float64, n int) []float64 {
	sorted := make([]float64, len(xs))
	copy(sorted, xs)
	sort.Float64s(sorted)

	res := []float64{}

	for i := len(sorted) - 1; i >= 0 && len(res) < n; i-- {
		res = append(res, sorted[i])
	}

	return res
}

func showRatings(text string, xs []float64) {
	fmt.Println(text, xs)
}

func showStats(xs []float64) {
	mean, _ := Mean(xs)
	median, _ := Median(xs)
	lo, hi, _ := MinMax(xs)
	fmt.Printf("mean %.2f, median %.2f, min %g, max %g\n", mean, median, lo, hi)
}

func showChart(xs []float64) {
	h := Histogram(xs)

	for stars := 5; stars >= 1; stars-- {
		count := h[stars-1]

		bar := ""
		for i := 0; i < count; i++ {
			bar = bar + "#"
		}

		fmt.Printf("%d stars | %-4s %d\n", stars, bar, count)
	}
}

func showTop(xs []float64, n int) {
	fmt.Printf("top %d: %v\n", n, TopN(xs, n))
}

func showEmpty() {
	empty := []float64{}

	_, err := Mean(empty)
	fmt.Println("Mean(empty):", err)

	_, err = Median(empty)
	fmt.Println("Median(empty):", err)

	_, _, err = MinMax(empty)
	fmt.Println("MinMax(empty):", err)
}

func main() {
	ratings := []float64{4.5, 3, 5, 2.5, 4, 5, 3.5, 1, 4.5}

	showRatings("ratings:", ratings)
	showStats(ratings)
	showChart(ratings)
	showTop(ratings, 3)
	showTop(ratings, 20)
	showRatings("ratings unchanged:", ratings)
	showEmpty()
}
