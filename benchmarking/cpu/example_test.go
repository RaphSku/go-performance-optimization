package benchmarking_test

import (
	"testing"

	benchmarking "example.com/benchmarking/cpu"
	"github.com/stretchr/testify/assert"
)

func TestInefficientFibonacci(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		n         int
		expOutput int
	}{
		{name: "small", n: 3, expOutput: 2},
		{name: "middle", n: 10, expOutput: 55},
		{name: "large", n: 25, expOutput: 75025},
		{name: "xxl", n: 40, expOutput: 102334155},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actOutput := benchmarking.InefficientFibonacci(c.n)
			assert.Equal(t, c.expOutput, actOutput)
		})
	}
}

func TestEfficientFibonacci(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		n         int
		expOutput int
	}{
		{name: "small", n: 3, expOutput: 2},
		{name: "middle", n: 10, expOutput: 55},
		{name: "large", n: 25, expOutput: 75025},
		{name: "xxl", n: 40, expOutput: 102334155},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actOutput := benchmarking.EfficientFibonacci(c.n)
			assert.Equal(t, c.expOutput, actOutput)
		})
	}
}

func TestVeryEfficientFibonacci(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		n         int
		expOutput int
	}{
		{name: "small", n: 3, expOutput: 2},
		{name: "middle", n: 10, expOutput: 55},
		{name: "large", n: 25, expOutput: 75025},
		{name: "xxl", n: 40, expOutput: 102334155},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actOutput := benchmarking.VeryEfficientFibonacci(c.n)
			assert.Equal(t, c.expOutput, actOutput)
		})
	}
}
