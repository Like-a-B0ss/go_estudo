package main

import (
	"errors"
	"fmt"
)

func main() {

	fmt.Println("// =========================")
	fmt.Println("// Erros como valor")
	fmt.Println("// =========================")

	resultado, err := dividir(10, 0)

	if err != nil {
		fmt.Println("Erro na divisão:", err)
	} else {
		fmt.Println("Resultado da divisão:", resultado)
	}

	idade, err := converterIdade(-10)
	if err != nil {
		fmt.Println("Erro na conversão de idade:", err)
	} else {
		fmt.Println("Idade convertida:", idade)
	}
}

func dividir(a int, b int) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("divisão por zero não é permitida")
	}
	return float64(a) / float64(b), nil
}

func converterIdade(s int) (string, error) {
	if s < 0 {
		return "", errors.New("idade não pode ser negativa")
	}
	return fmt.Sprintf("Idade: %d", s), nil
}

// errors.New cria um erro simples em Go.
//
// Ele é usado quando você quer representar uma falha com uma mensagem fixa.
//
// Para usar, é preciso importar o pacote "errors".
//
// O valor retornado por errors.New tem o tipo error.
//
// Em Go, o tipo error é o padrão usado para indicar que algo deu errado
// durante a execução do programa.
//
// A convenção da linguagem é:
// - nil no erro significa que deu certo
// - um valor diferente de nil significa que houve erro
//
// errors.New é mais indicado quando a mensagem do erro não depende de valores
// dinâmicos e pode ser escrita de forma fixa.
//
// Ele é útil para deixar explícito que determinada condição representa uma falha
// que deve ser tratada por quem chamou a função.
//
// Normalmente ele aparece em retornos de função que devolvem um valor e um error.
//
// Se a mensagem do erro precisar incluir valores variáveis, o ideal costuma ser
// usar fmt.Errorf em vez de errors.New.
//
// Resumindo:
// - cria um erro simples
// - retorna um valor do tipo error
// - é usado para mensagens fixas
// - ajuda a tratar falhas de forma explícita em Go
