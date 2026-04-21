package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {

	fmt.Println("// =========================")
	fmt.Println("// Argumentos CLI")
	fmt.Println("// =========================")

	// os.Args[0] = nome do programa/comando
	// os.Args[1] = primeiro argumento do usuário

	if len(os.Args) < 2 {
		fmt.Println("Uso: go run . <numero>")
		return
	}
	if len(os.Args) > 2 {
		fmt.Println("Erro: apenas um argumento é permitido.")
		return
	}

	numStr := os.Args[1]

	num, err := strconv.Atoi(numStr)
	if err != nil {
		fmt.Println("Erro: o argumento precisa ser um número inteiro válido.")
		return
	}

	fmt.Println("Número informado:", num)
	fmt.Println("Dobro:", num*2)
}
