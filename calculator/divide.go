package calculator

func Divide(a, b int) float64 {
	if b == 0 {
		return 0 // or panic("division by zero")
	}
	return float64(a) / float64(b)
}