package calculator

func Sum_n_to_zero(n int) int {
	if n == 0 {
		return 0
	}
	return n + Sum_n_to_zero(n-1)
}
