package main

import "fmt"

func main() {

	fmt.Println("// =========================")
	fmt.Println("// Funções e Retornos")
	fmt.Println("// =========================")

	resultado_soma := soma(5, 3)
	fmt.Println("Resultado da soma:", resultado_soma)

	resultado_subtracao := subtracao(10, 4)
	fmt.Println("Resultado da subtração:", resultado_subtracao)

	resultado_media := media(7, 9)
	fmt.Println("Resultado da média:", resultado_media)

	resultado_divisao, err := divisao(10, 2)
	if err != nil {
		fmt.Println("Erro na divisão:", err)
	} else {
		fmt.Println("Resultado da divisão:", resultado_divisao)
	}

	tamanho, primeira_letra := tamanhoString("Hello, Go!")
	fmt.Println("Tamanho da string:", tamanho)
	fmt.Println("Primeira letra:", primeira_letra)
}

func soma(a int, b int) int {
	return a + b
}

func subtracao(a int, b int) int {
	return a - b
}

func media(a int, b int) float64 {
	return float64(a+b) / 2
}

func divisao(a int, b int) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("divisão por zero não é permitida")
	}

	return float64(a) / float64(b), nil

}

func tamanhoString(s string) (int, string) {
	runas := []rune(s)

	if len(runas) == 0 {
		return 0, ""
	}

	return len(runas), string(runas[0])
}
