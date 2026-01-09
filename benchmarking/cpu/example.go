package benchmarking

import "math"

func InefficientFibonacci(n int) int {
	if n == 1 {
		return 1
	}
	if n == 2 {
		return 1
	}

	return InefficientFibonacci(n-2) + InefficientFibonacci(n-1)
}

func EfficientFibonacci(n int) int {
	dp := []int{1, 1}
	for i := 2; i < n; i++ {
		dp = append(dp, dp[i-2]+dp[i-1])
	}

	return dp[len(dp)-1]
}

// Note: Only for n < 70, otherwise problems due to floating point errors
func VeryEfficientFibonacci(n int) int {
	sqrt5 := math.Sqrt(5)
	phi := (1 + sqrt5) / 2
	psi := (1 - sqrt5) / 2

	fibo := 1 / sqrt5 * (math.Pow(phi, float64(n)) - math.Pow(psi/2, float64(n)))
	return int(math.Round(fibo))
}
