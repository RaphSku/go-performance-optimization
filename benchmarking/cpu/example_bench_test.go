package benchmarking_test

import (
	"testing"

	benchmarking "example.com/benchmarking/cpu"
)

func BenchmarkInefficientFibonacci(b *testing.B) {
	cases := []struct {
		name string
		n    int
	}{
		{name: "small", n: 3},
		{name: "middle", n: 10},
		{name: "large", n: 25},
		{name: "xxl", n: 40},
	}

	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()

			for b.Loop() {
				_ = benchmarking.InefficientFibonacci(c.n)
			}
		})
	}
}

func BenchmarkEfficientFibonacci(b *testing.B) {
	cases := []struct {
		name string
		n    int
	}{
		{name: "small", n: 3},
		{name: "middle", n: 10},
		{name: "large", n: 25},
		{name: "xxl", n: 40},
	}

	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()

			for b.Loop() {
				_ = benchmarking.EfficientFibonacci(c.n)
			}
		})
	}
}

func BenchmarkVeryEfficientFibonacci(b *testing.B) {
	cases := []struct {
		name string
		n    int
	}{
		{name: "small", n: 3},
		{name: "middle", n: 10},
		{name: "large", n: 25},
		{name: "xxl", n: 40},
	}

	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()

			for b.Loop() {
				_ = benchmarking.VeryEfficientFibonacci(c.n)
			}
		})
	}
}
