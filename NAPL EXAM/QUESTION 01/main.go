package main

import "fmt"

func main() {
	var num1, num2 float64
	var op string
	var n int

	// Calculator
	fmt.Print("Enter first number: ")
	fmt.Scan(&num1)

	fmt.Print("Enter second number: ")
	fmt.Scan(&num2)

	fmt.Print("Enter operator (+, -, *, /): ")
	fmt.Scan(&op)

	switch op {
	case "+":
		fmt.Printf("Result: %.2f\n", num1+num2)

	case "-":
		fmt.Printf("Result: %.2f\n", num1-num2)

	case "*":
		fmt.Printf("Result: %.2f\n", num1*num2)

	case "/":
		if num2 == 0 {
			fmt.Println("Cannot divide by zero")
		} else {
			fmt.Printf("Result: %.2f\n", num1/num2)
		}

	default:
		fmt.Println("Invalid operator")
	}

	// Multiplication Table
	fmt.Print("Enter an integer: ")
	fmt.Scan(&n)

	fmt.Println("Multiplication Table:")
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d x %d = %d\n", n, i, n*i)
	}

	// Even or Odd
	if n%2 == 0 {
		fmt.Println(n, "is Even")
	} else {
		fmt.Println(n, "is Odd")
	}
}
