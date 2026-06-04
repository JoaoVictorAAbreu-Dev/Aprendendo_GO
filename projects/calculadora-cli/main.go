package main

import (
	"flag"
	"fmt"
	"math"
	"os"
)

func main() {
	var (
		a  float64
		b  float64
		op string
	)

	flag.Float64Var(&a, "a", 0, "primeiro numero")
	flag.Float64Var(&b, "b", 0, "segundo numero")
	flag.StringVar(&op, "op", "add", "operacao: add, sub, mul, div, pow, mod")
	flag.Parse()

	result, err := calculate(a, b, op)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}

	fmt.Printf("%.4f\n", result)
}

func calculate(a, b float64, op string) (float64, error) {
	switch op {
	case "add":
		return a + b, nil
	case "sub":
		return a - b, nil
	case "mul":
		return a * b, nil
	case "div":
		if b == 0 {
			return 0, fmt.Errorf("divisao por zero")
		}
		return a / b, nil
	case "pow":
		return math.Pow(a, b), nil
	case "mod":
		if b == 0 {
			return 0, fmt.Errorf("modulo por zero")
		}
		return math.Mod(a, b), nil
	default:
		return 0, fmt.Errorf("operacao invalida: %s", op)
	}
}

