package main

import "fmt"

func Calc(a int, op string, b int) (result int, err error) {
	defer func() {
		x := recover()
		if x != nil {
			result = 0
			err = fmt.Errorf("calc %d %s %d: %v", a, op, b, x)
		}
	}()

	switch op {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "*":
		result = a * b
	case "/":
		result = a / b
	case "%":
		result = a % b
	case "^":
		if b < 0 {
			panic("negative exponent")
		}
		result = 1
		for i := 1; i <= b; i++ {
			result *= a
		}
	default:
		panic(fmt.Sprintf("unknown operator %q", op))
	}

	return result, err
}

func printCalc(a int, op string, b int) {
	res, err := Calc(a, op, b)

	if err != nil {
		fmt.Println(a, op, b, "error:", err)
	} else {
		fmt.Println(a, op, b, "=", res)
	}
}

func main() {
	printCalc(7, "+", 5)
	printCalc(7, "-", 12)
	printCalc(7, "*", 6)
	printCalc(7, "/", 2)
	printCalc(7, "/", 0)
	printCalc(7, "%", 0)
	printCalc(2, "^", 10)
	printCalc(2, "^", -1)
	printCalc(7, "?", 5)

	fmt.Println("calculator still running")
}
