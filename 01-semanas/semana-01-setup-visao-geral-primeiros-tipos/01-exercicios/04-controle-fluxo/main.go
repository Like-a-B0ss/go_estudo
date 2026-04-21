package main

import "fmt"

func main() {

	fmt.Println("// =========================")
	fmt.Println("// If-else")
	fmt.Println("// =========================")
	var nota int = 59

	fmt.Println("Nota: ", nota)
	if nota >= 90 {
		fmt.Println("Excelente")
	} else if nota >= 80 {
		fmt.Println("Muito bom")
	} else if nota >= 70 {
		fmt.Println("Bom")
	} else if nota >= 60 {
		fmt.Println("Suficiente")
	} else {
		fmt.Println("Insuficiente")
	}

	fmt.Println("// =========================")
	fmt.Println("// For")
	fmt.Println("// =========================")

	for i := 0; i <= 10; i++ {
		fmt.Println("Contagem: ", i)
	}

	fmt.Println("// =========================")
	fmt.Println("// For com if")
	fmt.Println("// =========================")

	y := 0
	for x := 0; x <= 10; x++ {
		if x%2 == 0 {
			y = y + x
			fmt.Println("Número somado: ", x)
		}
	}
	fmt.Println("Soma total dos números pares: ", y)

	fmt.Println("// =========================")
	fmt.Println("// If com declaração de variável curta")
	fmt.Println("// =========================")

	if idade := 18; idade >= 18 {
		fmt.Println("Você é maior de idade.")
	} else if idade >= 17 {
		fmt.Println("Você é menor de idade.")
	}
}
