// code by Jeerasak Ananta
// 15 07 2025
// SE RMUTL
package main

import (
	"fmt"
	"hello/calculator"
	"time"
)

func main() {
	fmt.Println("========================================")
	fmt.Println("Welcome to Software Engineering class   ")
	fmt.Println("========================================")
	fmt.Println("Date: ", time.Now())

	a, b := 10, 2

	fmt.Println("Sum: A + B = : ", calculator.Add(a, b))
	fmt.Println("Multiply: ", calculator.Multiply(a, b))
	fmt.Println("Divide: ", calculator.Divide(a, b))
	fmt.Println("========================================")
}
