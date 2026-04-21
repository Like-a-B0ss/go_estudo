package main

import (
	"fmt"
)

func main() {

	fmt.Println("// =========================")
	fmt.Println("// Calculadora com funções")
	fmt.Println("// =========================")

	a := 10
	b := 0

	fmt.Println("Soma de", a, "e", b, "é", soma(a, b))
	fmt.Println("Subtração de", a, "e", b, "é", subtracao(a, b))
	fmt.Println("Multiplicação de", a, "e", b, "é", multiplicacao(a, b))
	resultado, err := divisao(a, b)
	if err != nil {
		fmt.Println("Erro:", err)
	} else {
		fmt.Println("Divisão de", a, "e", b, "é", resultado)
	}
}

func soma(a int, b int) int {
	return a + b
}

func subtracao(a int, b int) int {
	return a - b
}

func multiplicacao(a int, b int) int {
	return a * b
}

func divisao(a int, b int) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("divisão por zero não é permitida")
	}
	return float64(a) / float64(b), nil
}
