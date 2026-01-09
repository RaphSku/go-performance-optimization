package benchmarking_test

import (
	"math/rand"
	"testing"
	"time"

	benchmarking "example.com/benchmarking/memory"
)

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateRandomString(n int) string {
	b := make([]byte, n)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := range b {
		b[i] = alphabet[r.Intn(len(alphabet))]
	}

	return string(b)
}

func BenchmarkInefficientWrite(b *testing.B) {
	cases := []struct {
		name string
		data string
	}{
		{name: "small", data: generateRandomString(10)},
		{name: "mid", data: generateRandomString(1000)},
		{name: "large", data: generateRandomString(100000)},
	}

	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()

			for b.Loop() {
				_ = benchmarking.InefficientParsing(c.data)
			}
		})
	}
}

func BenchmarkEfficientWrite(b *testing.B) {
	cases := []struct {
		name string
		data string
	}{
		{name: "small", data: generateRandomString(10)},
		{name: "mid", data: generateRandomString(1000)},
		{name: "large", data: generateRandomString(100000)},
	}

	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()

			for b.Loop() {
				_ = benchmarking.EfficientParsing(c.data)
			}
		})
	}
}
