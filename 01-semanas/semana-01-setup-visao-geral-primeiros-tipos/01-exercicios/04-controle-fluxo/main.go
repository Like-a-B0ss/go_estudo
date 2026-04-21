package main

import "fmt"

func main() {

	println("// =========================")
	println("// If-else")
	println("// =========================")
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

	println("// =========================")
	println("// For")
	println("// =========================")

	for i := 0; i <= 10; i++ {
		fmt.Println("Contagem: ", i)
	}

	println("// =========================")
	println("// For com if")
	println("// =========================")

	y := 0
	for x := 0; x <= 10; x++ {
		if x%2 == 0 {
			y = y + x
			fmt.Println("Número somado: ", x)
		}
	}
	fmt.Println("Soma total dos números pares: ", y)
}
